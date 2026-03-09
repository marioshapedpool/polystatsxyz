package steam

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const nextCodeEndpoint = "https://api.steampowered.com/ICSGOPlayers_730/GetNextMatchSharingCode/v1"

type Client struct {
	APIKey   string
	SteamID  string
	AuthCode string // Game Authentication Code de CS2
}

type nextCodeResponse struct {
	Result struct {
		NextCode string `json:"nextcode"`
	} `json:"result"`
}

// GetNextShareCode devuelve el siguiente share code a partir de knownCode.
// Devuelve ("n/a", nil) si no hay más partidas nuevas.
func (c *Client) GetNextShareCode(knownCode string) (string, error) {
	params := url.Values{}
	params.Set("key", c.APIKey)
	params.Set("steamid", c.SteamID)
	params.Set("steamidkey", c.AuthCode)
	params.Set("knowncode", knownCode)

	resp, err := http.Get(nextCodeEndpoint + "?" + params.Encode())
	if err != nil {
		return "", fmt.Errorf("error llamando a Steam API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 429 {
		return "", fmt.Errorf("rate limit de Steam API alcanzado (429)")
	}
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Steam API devolvió %d: %s", resp.StatusCode, string(body))
	}

	var result nextCodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("error decodificando respuesta: %w", err)
	}

	return result.Result.NextCode, nil
}

// FetchNewCodes recorre todos los share codes nuevos a partir de lastKnown.
// Llama a onNew(code) por cada uno nuevo encontrado.
// Devuelve el último code procesado.
func (c *Client) FetchNewCodes(lastKnown string, onNew func(code string)) (string, error) {
	current := lastKnown
	count := 0

	for {
		next, err := c.GetNextShareCode(current)
		if err != nil {
			return current, err
		}

		if next == "n/a" || next == "" {
			if count == 0 {
				fmt.Println("No hay partidas nuevas desde el último check.")
			}
			break
		}

		onNew(next)
		current = next
		count++

		time.Sleep(1 * time.Second) // ← esto evita el 429
	}

	return current, nil
}
