package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	// Verifica se yt-dlp está instalado
	_, err := exec.LookPath("yt-dlp")
	if err != nil {
		fmt.Println("yt-dlp não encontrado. Instalando yt-dlp...")
		// Cria diretório
		ytDlpDir := filepath.Join(os.Getenv("USERPROFILE"), "yt-dlp")
		os.MkdirAll(ytDlpDir, 0755)
		// Baixa yt-dlp
		resp, err := http.Get("https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe")
		if err != nil {
			fmt.Println("Erro ao baixar yt-dlp:", err)
			return
		}
		defer resp.Body.Close()
		out, err := os.Create(filepath.Join(ytDlpDir, "yt-dlp.exe"))
		if err != nil {
			fmt.Println("Erro ao criar arquivo:", err)
			return
		}
		defer out.Close()
		_, err = io.Copy(out, resp.Body)
		if err != nil {
			fmt.Println("Erro ao salvar yt-dlp:", err)
			return
		}
		// Adiciona ao PATH permanentemente
		currentPath := os.Getenv("PATH")
		newPath := currentPath + ";" + ytDlpDir
		cmd := exec.Command("setx", "PATH", newPath)
		err = cmd.Run()
		if err != nil {
			fmt.Println("Erro ao definir PATH:", err)
			return
		}
		// Atualiza PATH na sessão atual
		os.Setenv("PATH", newPath)
		fmt.Println("yt-dlp instalado com sucesso.")
	}

	// Solicita URL do vídeo
	fmt.Print("Digite a URL do vídeo: ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	url := strings.TrimSpace(scanner.Text())

	// Solicita tipo
	fmt.Print("Baixar como (mp4/mp3)? (padrão: mp4): ")
	scanner.Scan()
	typ := strings.TrimSpace(scanner.Text())
	if typ == "" {
		typ = "mp4"
	}
	if typ != "mp4" && typ != "mp3" {
		fmt.Println("Tipo inválido. Use 'mp4' ou 'mp3'.")
		return
	}

	downloadPath := filepath.Join(os.Getenv("USERPROFILE"), "Downloads")
	var format string
	var args []string
	if typ == "mp4" {
		format = "bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/best"
		args = []string{"-o", filepath.Join(downloadPath, "%(title)s.%(ext)s"), "-f", format, url}
	} else {
		args = []string{"-o", filepath.Join(downloadPath, "%(title)s.%(ext)s"), "-f", "bestaudio", "--extract-audio", "--audio-format", "mp3", url}
	}

	// Executa yt-dlp
	cmd := exec.Command("yt-dlp", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		fmt.Println("Falha ao baixar o vídeo. Tente atualizar yt-dlp com 'yt-dlp -U' e tente novamente.")
	} else {
		fmt.Println("Vídeo baixado com sucesso para", downloadPath)
	}
}
