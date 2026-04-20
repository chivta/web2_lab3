package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
)

const (
	StudentName  = "Vlasenko Artem"
	StudentGroud = "KP-31"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fmt.Sprintf("Hello from %s %s", StudentName, StudentGroud)))
	})

	tlsCfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		MaxVersion: tls.VersionTLS12,
		CipherSuites: []uint16{
			tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		},
	}

	srv := &http.Server{
        Addr:      ":8443",
        Handler:   mux,
        TLSConfig: tlsCfg,
    }

	log.Fatal(srv.ListenAndServeTLS("cert.pem", "key.pem"))
}
