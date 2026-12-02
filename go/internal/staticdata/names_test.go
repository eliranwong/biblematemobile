package staticdata

import "testing"

func TestListBibleNames(t *testing.T) {
	names := ListBibleNames()
	if len(names) < 2600 {
		t.Fatalf("names = %d", len(names))
	}
	if names[0].Name != "Aaron" {
		t.Fatalf("first name = %s", names[0].Name)
	}
	var aaron BibleName
	for _, n := range names {
		if n.Name == "Aaron" {
			aaron = n
			break
		}
	}
	if aaron.Meaning != "A Teacher; Lofty; Mountain Of Strength" {
		t.Fatalf("Aaron meaning = %q", aaron.Meaning)
	}
	if names[1].Name != "Abaddon" {
		t.Fatalf("second name = %s", names[1].Name)
	}
	var caleb, harran BibleName
	for _, n := range names {
		if n.Name == "Caleb-Ephratah" {
			caleb = n
		}
		if n.Name == "Harran" {
			harran = n
		}
	}
	if caleb.Meaning != "See Ephratah" || harran.Meaning != "See Charran" {
		t.Fatalf("cross names = %q / %q", caleb.Meaning, harran.Meaning)
	}
}
