package notes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type googleDrive struct {
	syncer *Syncer
	http   *http.Client
	token  string
}

func newGoogleDrive(ctx context.Context, s *Syncer) (*googleDrive, error) {
	s.mu.Lock()
	tok := s.token
	creds := s.creds
	client := s.client
	s.mu.Unlock()
	if tok == nil || tok.RefreshToken == "" {
		return nil, fmt.Errorf("sign in to Google Drive first")
	}
	access := tok.AccessToken
	if access == "" || time.Now().After(tok.Expiry.Add(-time.Minute)) {
		fresh, err := refreshToken(ctx, client, creds, tok.RefreshToken)
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.token = fresh
		s.mu.Unlock()
		_ = s.saveToken()
		access = fresh.AccessToken
	}
	return &googleDrive{syncer: s, http: client, token: access}, nil
}

func (g *googleDrive) List(ctx context.Context) ([]remoteFile, error) {
	var out []remoteFile
	page := ""
	for {
		q := url.Values{}
		q.Set("spaces", "appDataFolder")
		q.Set("pageSize", "100")
		q.Set("fields", "nextPageToken,files(id,name,modifiedTime)")
		q.Set("q", "trashed=false")
		if page != "" {
			q.Set("pageToken", page)
		}
		var payload struct {
			Next  string `json:"nextPageToken"`
			Files []struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Modified string `json:"modifiedTime"`
			} `json:"files"`
		}
		if err := g.getJSON(ctx, "https://www.googleapis.com/drive/v3/files?"+q.Encode(), &payload); err != nil {
			return nil, err
		}
		for _, f := range payload.Files {
			mod, _ := time.Parse(time.RFC3339, f.Modified)
			out = append(out, remoteFile{ID: f.ID, Name: f.Name, Modified: mod})
		}
		if payload.Next == "" {
			break
		}
		page = payload.Next
	}
	return out, nil
}

func (g *googleDrive) Get(ctx context.Context, id string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/drive/v3/files/"+url.PathEscape(id)+"?alt=media", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	res, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if res.StatusCode >= 300 {
		return "", fmt.Errorf("could not read a Drive note: %s", strings.TrimSpace(string(raw)))
	}
	return string(raw), nil
}

func (g *googleDrive) Put(ctx context.Context, id, name, body string) (string, error) {
	meta := map[string]any{"name": name}
	endpoint := "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart"
	method := http.MethodPost
	if id == "" {
		meta["parents"] = []string{"appDataFolder"}
	} else {
		endpoint = "https://www.googleapis.com/upload/drive/v3/files/" + url.PathEscape(id) + "?uploadType=multipart"
		method = http.MethodPatch
	}
	metaJSON, _ := json.Marshal(meta)
	boundary := "biblemate-note"
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "--%s\r\nContent-Type: application/json; charset=UTF-8\r\n\r\n%s\r\n", boundary, metaJSON)
	fmt.Fprintf(&buf, "--%s\r\nContent-Type: application/json\r\n\r\n%s\r\n--%s--", boundary, body, boundary)
	req, err := http.NewRequestWithContext(ctx, method, endpoint, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Content-Type", "multipart/related; boundary="+boundary)
	res, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		return "", fmt.Errorf("could not save a note to Drive: %s", strings.TrimSpace(string(raw)))
	}
	var saved struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &saved)
	if saved.ID == "" {
		saved.ID = id
	}
	return saved.ID, nil
}

func (g *googleDrive) Delete(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, "https://www.googleapis.com/drive/v3/files/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	res, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 && res.StatusCode != http.StatusNotFound {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("could not remove a Drive note: %s", strings.TrimSpace(string(raw)))
	}
	return nil
}

func (g *googleDrive) getJSON(ctx context.Context, endpoint string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	res, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if res.StatusCode >= 300 {
		return fmt.Errorf("could not list Drive notes: %s", strings.TrimSpace(string(raw)))
	}
	return json.Unmarshal(raw, dest)
}
