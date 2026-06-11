package main

import (
	"bufio"
	"encoding/json" // Library untuk konversi data ke format JSON
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Struktur data untuk Knowledge Base Keamanan
type SecurityInsight struct {
	AttackName string
	Analysis   string
	Solution   string
	Decision   string
}

// Struktur data khusus untuk disimpan ke file JSON
type SecurityLogReport struct {
	Timestamp  string `json:"timestamp"`
	AttackType string `json:"attack_type"`
	IP         string `json:"ip_address"`
	RawLog     string `json:"raw_log"`
	DecodedURL string `json:"decoded_url,omitempty"` // sembunyikan jika tidak ada enkoding
	Action     string `json:"action_taken"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("❌ Error: Masukkan nama file log-nya, bro!")
		os.Exit(1)
	}
	filePath := os.Args[1]

	fmt.Println("==================================================================")
	fmt.Printf("🛡️  GoLog-Scout DAEMON v3.0 [SIEM Enterprise Edition]\n")
	fmt.Printf("📡 Mengintai Live Stream & Mencatat Database JSON: %s\n", filePath)
	fmt.Println("==================================================================")

	logChannel := make(chan string)

	go liveTailFile(filePath, logChannel)

	securityAnalyzer(logChannel)
}

func liveTailFile(filePath string, outputChan chan string) {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("❌ Gagal membuka file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	file.Seek(0, io.SeekEnd)
	reader := bufio.NewReader(file)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				time.Sleep(500 * time.Millisecond)
				continue
			}
			fmt.Printf("❌ Error membaca live stream: %v\n", err)
			return
		}
		outputChan <- line
	}
}

func securityAnalyzer(inputChan chan string) {
	regexPathTraversal := regexp.MustCompile(`(?i)(\.\.\/|\.\.\\|etc\/passwd|boot\.ini)`)
	regexSQLI := regexp.MustCompile(`(?i)(UNION\s+SELECT|'--|' OR '1'='1)`)
	regexXSS := regexp.MustCompile(`(?i)(<script>|javascript:|alert\()`)
	regexMaliciousLink := regexp.MustCompile(`(?i)(\?redirect=http|\?url=http|\?next=http|phishing|malicious)`)
	regexDangerousFile := regexp.MustCompile(`(?i)(\/uploads\/.*\.php|\.exe|\.sh|\.bat|\?cmd=|\?exec=)`)
	regexIP := regexp.MustCompile(`\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`)

	knowledgeBase := map[string]SecurityInsight{
		"TRAVERSAL": {AttackName: "DIRECTORY TRAVERSAL", Analysis: "Hacker memanipulasi path direktori (../).", Solution: "Validasi strict file path backend.", Decision: "BLOKIR IP VIA FIREWALL"},
		"SQLI":      {AttackName: "SQL INJECTION", Analysis: "Hacker exploit query database.", Solution: "Gunakan Prepared Statements.", Decision: "REKOMENDASI: BLOKIR IP"},
		"XSS":       {AttackName: "CROSS-SITE SCRIPTING", Analysis: "Injeksi JavaScript jahat.", Solution: "Sanitasi HTML input.", Decision: "REKOMENDASI: BLOKIR IP"},
		"MAL_LINK":  {AttackName: "MALICIOUS LINK", Analysis: "Phishing open redirect.", Solution: "Whitelist domain redirect.", Decision: "DROP REQUEST"},
		"DAN_FILE":  {AttackName: "DANGEROUS FILE / WEBSHELL", Analysis: "CRITICAL! Eksekusi malware/webshell.", Solution: "Matikan eksekusi script folder upload.", Decision: "BAN IP SEGERA!"},
	}

	for lineText := range inputChan {
		decodedLine, err := url.QueryUnescape(lineText)
		if err != nil {
			decodedLine = lineText
		}

		var detectedKey string

		if regexPathTraversal.MatchString(decodedLine) {
			detectedKey = "TRAVERSAL"
		} else if regexDangerousFile.MatchString(decodedLine) {
			detectedKey = "DAN_FILE"
		} else if regexSQLI.MatchString(decodedLine) {
			detectedKey = "SQLI"
		} else if regexXSS.MatchString(decodedLine) {
			detectedKey = "XSS"
		} else if regexMaliciousLink.MatchString(decodedLine) {
			detectedKey = "MAL_LINK"
		}

		if detectedKey != "" {
			insight := knowledgeBase[detectedKey]
			hackerIP := regexIP.FindString(decodedLine)
			if hackerIP == "" {
				hackerIP = "UNKNOWN_IP"
			}

			// Cetak Visual ke Terminal
			fmt.Println("\n------------------------------------------------------------------")
			fmt.Printf("🚨 ALERT: %s TERDETEKSI!\n", insight.AttackName)
			fmt.Printf("[Aktor Hacker]: %s\n", hackerIP)
			fmt.Printf("[Log Mentah]  : %s", strings.TrimSpace(lineText))
			if lineText != decodedLine {
				fmt.Printf("\n🔓 [BONGKAR URL]: %s", strings.TrimSpace(decodedLine))
			}
			fmt.Println("\n------------------------------------------------------------------")

			// Eksekusi Windows Firewall jika Krusial
			if (detectedKey == "TRAVERSAL" || detectedKey == "DAN_FILE") && hackerIP != "UNKNOWN_IP" {
				fmt.Printf("⚡ [FIREWALL] Mengirim perintah blokir otomatis untuk: %s...\n", hackerIP)
				exec.Command("netsh", "advfirewall", "firewall", "add", "rule", "name=GoLog-Block", "dir=in", "action=block", "remoteip="+hackerIP).Run()
			}

			// mapping struct ke JSON Report (IP sudah difix)
			report := SecurityLogReport{
				Timestamp:  time.Now().Format("2006-01-02 15:04:05"),
				AttackType: insight.AttackName,
				IP:         hackerIP,
				RawLog:     strings.TrimSpace(lineText),
				Action:     insight.Decision,
			}
			if lineText != decodedLine {
				report.DecodedURL = strings.TrimSpace(decodedLine)
			}

			// Panggil fungsi tulis file JSON
			saveToJSON(report)
		}
	}
}

// Fungsi bantu ditaruh di luar fungsi analyzer (tidak nested)
func saveToJSON(report SecurityLogReport) {
	file, err := os.OpenFile("security_report.json", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Printf("⚠️  [DATABASE ERROR] Gagal membuka file log JSON: %v\n", err)
		return
	}
	defer file.Close()

	jsonData, err := json.Marshal(report)
	if err != nil {
		fmt.Printf("⚠️  [JSON ERROR] Gagal serialisasi data: %v\n", err)
		return
	}

	file.Write(jsonData)
	file.WriteString("\n")
	fmt.Println("💾 [DATABASE] Insiden berhasil direkam ke security_report.json")
}