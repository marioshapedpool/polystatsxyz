package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"polystatsxyz/db"
	"polystatsxyz/steam"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No se encontró el archivo .env, usando variables de entorno")
	}

	apiKey := os.Getenv("STEAM_API_KEY")
	steamID := os.Getenv("STEAM_ID")
	authCode := os.Getenv("STEAM_AUTH_CODE") // the Game Authentication Code

	if apiKey == "" || steamID == "" || authCode == "" {
		log.Fatal(`Faltan variables de entorno para Fase 1:
  STEAM_API_KEY   - tu Steam API key
  STEAM_ID        - tu Steam ID de 64 bits
  STEAM_AUTH_CODE - el Game Authentication Code de CS2 (no confundir con el de Steam Guard)`)
	}

	database, err := db.New("cs2tracker.db")
	if err != nil {
		log.Fatal("Error abriendo DB:", err)
	}
	defer database.Close()

	seedCode := os.Getenv("SEED_CODE")
	if seedCode != "" {
		if err := database.SaveCode(seedCode); err != nil {
			log.Println("Error guardando seed code:", err)
		}
	}

	lastCode, err := database.GetLastCode()
	if err != nil {
		log.Fatal("Error leyendo last_code:", err)
	}
	if lastCode == "" {
		log.Fatal(`No hay share code inicial. Agrega en tu .env:
  SEED_CODE=CSGO-XXXXX-XXXXX-XXXXX-XXXXX-XXXXX`)
	}

	fmt.Println("📌 Último code conocido:", lastCode)
	fmt.Println("🔍 Buscando nuevas partidas vía Steam API...")

	client := &steam.Client{
		APIKey:   apiKey,
		SteamID:  steamID,
		AuthCode: authCode,
	}

	newCount := 0
	lastSeen, err := client.FetchNewCodes(lastCode, func(code string) {
		isNew, _ := database.IsNew(code)
		if isNew {
			if err := database.SaveCode(code); err != nil {
				log.Println("Error guardando code:", err)
				return
			}
			newCount++
			fmt.Printf("🎮 Nuevo match #%d → %s\n", newCount, code)
		}
	})

	if err != nil {
		log.Println("⚠️  Error buscando nuevos codes:", err)
	} else {
		fmt.Printf("\n✅ Done. %d partida(s) nueva(s) encontrada(s).\n", newCount)
		fmt.Println("📌 Último code guardado:", lastSeen)
	}

	// ─── Fase 2: Obtener demo URLs via Node GC service ────────────────────────
	codes, err := database.GetCodesWithoutDemo()
	if err != nil {
		log.Fatal("Error leyendo codes sin demo:", err)
	}

	if len(codes) > 0 {
		fmt.Printf("\n🔗 Obteniendo URLs de demo para %d partidas...\n", len(codes))
		for _, code := range codes {
			url, err := fetchDemoURL(code) // llamada HTTP al Node service
			if err != nil {
				log.Printf("⚠️  GC error para %s: %v\n", code, err)
				continue
			}

			demPath, err := steam.DownloadDemo(url, "demos")
			if err != nil {
				log.Printf("⚠️  Error descargando demo: %v\n", err)
				continue
			}

			if err := database.MarkDemoDownloaded(code, demPath); err != nil {
				log.Printf("⚠️  Error marcando demo como descargada: %v\n", err)
			}
			fmt.Printf("✅ Demo lista en DB: %s\n", demPath)
			time.Sleep(2 * time.Second)
		}
	} else {
		fmt.Println("\n✅ No hay partidas pendientes de descargar.")
	}
}

func fetchDemoURL(shareCode string) (string, error) {
	gcServiceURL := os.Getenv("GC_SERVICE_URL")
	if gcServiceURL == "" {
		gcServiceURL = "http://localhost:3001"
	}

	resp, err := http.Get(gcServiceURL + "/demo?code=" + shareCode)
	if err != nil {
		return "", fmt.Errorf("error llamando al GC service: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		OK    bool   `json:"ok"`
		URL   string `json:"url"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("error decodificando respuesta del GC service: %w", err)
	}
	if !result.OK {
		return "", fmt.Errorf("GC service error: %s", result.Error)
	}
	return result.URL, nil
}
