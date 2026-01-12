package main

import (
	"fmt"
	"flag"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func main() {
	port := flag.String("port", "9090", "Porta do servidor")
	flag.Parse()
	addr := ":" + *port
	http.HandleFunc("/ping", handlePing)
	fmt.Printf("Servidor iniciado em http://localhost%s\n", addr)
	fmt.Println("Use: GET /ping?target=8.8.8.8 ou /ping?target=google.com")
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao iniciar servidor: %v\n", err)
		os.Exit(1)
	}
}

func handlePing(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("target")

	if target == "" {
		http.Error(w, "target parameter required", http.StatusBadRequest)
		return
	}

	target = strings.TrimSpace(target)
	strings.ReplaceAll(target, "https://", "")
	strings.ReplaceAll(target, "http://", "")

	if isIP(target) {
		if pingICMP(target) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "OK")
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, "Host offline")
		}
	} else {
		// Verificar HTTP/HTTPS
		if checkWebsite(target) {
			w.WriteHeader(http.StatusOK)
			fmt.Fprint(w, "OK")
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, "Website offline")
		}
	}
}

func isIP(target string) bool {
	ip := net.ParseIP(target)
	return ip != nil
}

func pingICMP(target string) bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", "1", "-w", "2000", target)
	} else {
		cmd = exec.Command("ping", "-c", "1", "-W", "2", target)
	}
	err := cmd.Run()
	return err == nil
}

func checkWebsite(target string) bool {
	if checkURL("https://" + target) {
		return true
	} else if checkURL("http://" + target) {
		return true
	} else {
		return false
	}

}

func checkURL(url string) bool {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Head(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode >= 200 && resp.StatusCode < 500
}
