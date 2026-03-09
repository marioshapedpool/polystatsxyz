package steam

import (
	"compress/bzip2"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// DownloadDemo descarga una demo .dem.bz2 y la descomprime en outputDir
// Devuelve el path del archivo .dem final
func DownloadDemo(url string, outputDir string) (string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("error creando directorio de demos: %w", err)
	}

	// Nombre del archivo desde la URL
	// ej: http://replay123.valve.net/730/003812345678901234_1234567890.dem.bz2
	base := filepath.Base(url)
	demName := strings.TrimSuffix(base, ".bz2")
	demPath := filepath.Join(outputDir, demName)

	// Si ya existe, no volver a descargar
	if _, err := os.Stat(demPath); err == nil {
		log.Printf("[downloader] Ya existe: %s, saltando descarga\n", demPath)
		return demPath, nil
	}

	log.Printf("[downloader] Descargando %s...\n", url)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("error descargando demo: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("error HTTP descargando demo: %d", resp.StatusCode)
	}

	// Descomprimir bzip2 en tiempo real mientras descargamos
	bzReader := bzip2.NewReader(resp.Body)

	outFile, err := os.Create(demPath)
	if err != nil {
		return "", fmt.Errorf("error creando archivo .dem: %w", err)
	}
	defer outFile.Close()

	written, err := io.Copy(outFile, bzReader)
	if err != nil {
		os.Remove(demPath) // limpiar archivo incompleto
		return "", fmt.Errorf("error descomprimiendo demo: %w", err)
	}

	log.Printf("[downloader] ✅ Demo guardada: %s (%.1f MB)\n", demPath, float64(written)/1024/1024)
	return demPath, nil
}
