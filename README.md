# Video Downloader

Um downloader de vídeos simples e eficiente escrito em Go, que utiliza o yt-dlp para baixar vídeos do YouTube e outras plataformas no Windows.

## Características

- ✅ Instalação automática do yt-dlp
- ✅ Download de vídeos em MP4 ou MP3
- ✅ Interface simples de linha de comando
- ✅ Otimizado para Windows

## Download

Baixe o executável pré-compilado na seção [Releases](../../releases).

### Arquivo disponível:
- `download.exe` - Para Windows (64-bit)

## Uso

1. Execute o programa `download.exe`
2. Digite a URL do vídeo quando solicitado
3. Escolha o formato (mp4 ou mp3)
4. O vídeo será baixado na pasta Downloads

```cmd
download.exe
```

## Desenvolvimento

### Pré-requisitos
- Go 1.21 ou superior

### Compilação local
```bash
go build -o download.exe .
```

## CI/CD

Este projeto usa GitHub Actions para compilação automática. A cada push para as branches main/master, o executável para Windows é compilado automaticamente e disponibilizado como artefato.

Para criar uma release:
1. Crie uma tag com o padrão `v*` (exemplo: `v1.0.0`)
2. Push a tag para o repositório
3. O GitHub Actions criará automaticamente uma release com o executável

```bash
git tag v1.0.0
git push origin v1.0.0
```

## Licença

MIT License