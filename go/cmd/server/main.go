package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	mobileapp "BibleMateMobile"
)

func main() {
	baseDir := flag.String("base-dir", "", "BibleMate data root (defaults to BIBLEMATE_HOME or ~/biblemate)")
	addr := flag.String("addr", "127.0.0.1:33356", "Listen address")
	flag.Parse()

	srv, err := mobileapp.StartServer(*baseDir, *addr)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
	fmt.Printf("BibleMate Mobile Go server listening on %s\n", srv.BaseURL)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	srv.Stop()
}
