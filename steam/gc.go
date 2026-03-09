package steam

import (
	"fmt"
	"log"
	"time"

	"github.com/Cludch/csgo-demodownloader/csgo"
	"github.com/Philipp15b/go-steam"
)

type GCClient struct {
	Username string
	Password string
}

type DemoInfo struct {
	ShareCode string
	URL       string
	MatchID   uint64
}

// GetDemoURL conecta al GC de Steam, pide la info del match y devuelve la URL de la demo
func (g *GCClient) GetDemoURL(shareCode string) (*DemoInfo, error) {
	client := steam.NewClient()
	cs := csgo.NewCSGO(client)

	// Canal para recibir el resultado
	resultCh := make(chan *DemoInfo, 1)
	errCh := make(chan error, 1)

	go func() {
		for event := range client.Events() {
			switch e := event.(type) {

			case *steam.ConnectedEvent:
				log.Println("[gc] Conectado a Steam, haciendo login...")
				client.Auth.LogOn(&steam.LogOnDetails{
					Username: g.Username,
					Password: g.Password,
				})

			case *steam.LoggedOnEvent:
				log.Println("[gc] Login exitoso, iniciando CS2...")
				_ = e
				client.GC.SetGamesPlayed(730) // CS2 app ID
				cs.ShakeHands()

			case *csgo.GCReadyEvent:
				log.Println("[gc] Game Coordinator listo, pidiendo match...")
				if err := cs.RequestMatch(shareCode); err != nil {
					errCh <- fmt.Errorf("error pidiendo match: %w", err)
					return
				}

			case *csgo.MatchResponse:
				if e.URL == "" {
					errCh <- fmt.Errorf("el GC no devolvió URL para el share code %s", shareCode)
					return
				}
				log.Printf("[gc] Demo URL recibida: %s\n", e.URL)
				resultCh <- &DemoInfo{
					ShareCode: shareCode,
					URL:       e.URL,
					MatchID:   e.MatchID,
				}

			case *steam.DisconnectedEvent:
				errCh <- fmt.Errorf("desconectado de Steam inesperadamente")
				return

			case error:
				errCh <- fmt.Errorf("error de Steam: %w", e)
				return
			}
		}
	}()

	// Conectar a Steam
	if err := client.Connect(); err != nil {
		return nil, fmt.Errorf("error conectando a Steam: %w", err)
	}
	defer client.Disconnect()

	// Esperar resultado con timeout
	select {
	case result := <-resultCh:
		return result, nil
	case err := <-errCh:
		return nil, err
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("timeout esperando respuesta del GC (30s)")
	}
}
