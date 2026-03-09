package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"polystatsxyz/db"
	"polystatsxyz/steam"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error cargando .env")
	}

	apiKey := os.Getenv("STEAM_API_KEY")
	steamID := os.Getenv("STEAM_ID")
	authCode := os.Getenv("STEAM_AUTH_CODE")

	if apiKey == "" || steamID == "" || authCode == "" {
		log.Fatal(`Faltan variables de entorno:
  STEAM_API_KEY   - tu Steam API key
  STEAM_ID        - tu Steam ID de 64 bits
  STEAM_AUTH_CODE - el Game Authentication Code de CS2`)
	}

	database, err := db.New("cs2tracker.db")
	if err != nil {
		log.Fatal("Error abriendo DB:", err)
	}
	defer database.Close()

	lastCode, err := database.GetLastCode()
	if err != nil {
		log.Fatal("Error leyendo last_code:", err)
	}
	if lastCode == "" {
		log.Fatal(`No hay share code inicial. Agrega en tu .env:
  SEED_CODE=CSGO-XXXXX-XXXXX-XXXXX-XXXXX-XXXXX`)
	}

	fmt.Println("📌 Último code conocido:", lastCode)
	fmt.Println("🔍 Buscando nuevas partidas...")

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

	gcClient := &steam.GCClient{
		Username: os.Getenv("STEAM_USERNAME"),
		Password: os.Getenv("STEAM_PASSWORD"),
	}

	for _, code := range codes {
		fmt.Printf("\n🔗 Obteniendo URL de demo para %s...\n", code)

		info, err := gcClient.GetDemoURL(code)
		if err != nil {
			log.Printf("⚠️  Error con %s: %v\n", code, err)
			continue
		}

		demPath, err := steam.DownloadDemo(info.URL, "demos")
		if err != nil {
			log.Printf("⚠️  Error descargando demo: %v\n", err)
			continue
		}

		fmt.Printf("✅ Demo lista: %s\n", demPath)
		time.Sleep(2 * time.Second) // respetar rate limit del GC
	}

	if err != nil {
		log.Fatal("Error fetching codes:", err)
	}

	fmt.Printf("\n✅ Done. %d partida(s) nueva(s) encontrada(s).\n", newCount)
	fmt.Println("📌 Último code guardado:", lastSeen)
}
