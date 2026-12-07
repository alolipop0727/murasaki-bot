package wa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	// format gambar yang lumrah keluar dari scraper
	_ "golang.org/x/image/webp"
	_ "image/gif"
	_ "image/png"

	xdraw "golang.org/x/image/draw"
)

const thumbMax = 72

// thumbImage — JPEG kecil buat preview bubble. Tanpa ini WhatsApp nampilin
// kotak abu-abu tanpa gambar sampai media diunduh penuh.
func thumbImage(data []byte) (thumb []byte, width, height uint32) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0
	}
	b := img.Bounds()
	width, height = uint32(b.Dx()), uint32(b.Dy())
	thumb = encodeThumb(img, thumbMax)
	return thumb, width, height
}

func encodeThumb(src image.Image, max int) []byte {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil
	}
	scale := 1.0
	if w > max || h > max {
		scale = float64(max) / float64(w)
		if sh := float64(max) / float64(h); sh < scale {
			scale = sh
		}
	}
	tw, th := int(float64(w)*scale), int(float64(h)*scale)
	if tw < 1 {
		tw = 1
	}
	if th < 1 {
		th = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 70}); err != nil {
		return nil
	}
	return buf.Bytes()
}

var (
	ffmpegPath  string
	ffprobePath string
)

func init() {
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		ffmpegPath = p
	}
	if p, err := exec.LookPath("ffprobe"); err == nil {
		ffprobePath = p
	}
}

// videoMeta — durasi + dimensi + frame pertama. Butuh ffmpeg/ffprobe; kalau
// nggak ada di host, balik nol semua dan video tetap terkirim tanpa preview.
func videoMeta(data []byte) (thumb []byte, seconds, width, height uint32) {
	if ffprobePath == "" && ffmpegPath == "" {
		return nil, 0, 0, 0
	}
	tmp, err := os.CreateTemp("", "wa-go-vid-*")
	if err != nil {
		return nil, 0, 0, 0
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, 0, 0, 0
	}
	tmp.Close()
	path := tmp.Name()
	if filepath.Ext(path) == "" {
		path += ".mp4"
		_ = os.Rename(tmp.Name(), path)
		defer os.Remove(path)
	}

	seconds, width, height = probeVideo(path)
	if ffmpegPath != "" {
		thumb = frameThumb(path)
	}
	return thumb, seconds, width, height
}

func probeVideo(path string) (seconds, width, height uint32) {
	if ffprobePath == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height:format=duration",
		"-of", "json",
		path,
	).Output()
	if err != nil {
		return
	}
	var payload struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &payload); err != nil {
		return
	}
	if len(payload.Streams) > 0 {
		width = uint32(payload.Streams[0].Width)
		height = uint32(payload.Streams[0].Height)
	}
	if d, err := strconv.ParseFloat(strings.TrimSpace(payload.Format.Duration), 64); err == nil && d > 0 {
		seconds = uint32(d + 0.5)
	}
	return
}

func frameThumb(path string) []byte {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// frame di detik 0 kadang hitam (fade-in), ambil ~0.5s; kalau gagal, detik 0.
	for _, seek := range []string{"0.5", "0"} {
		out, err := exec.CommandContext(ctx, ffmpegPath,
			"-v", "error",
			"-ss", seek,
			"-i", path,
			"-frames:v", "1",
			"-vf", fmt.Sprintf("scale=%d:-2", thumbMax),
			"-f", "mjpeg",
			"-q:v", "6",
			"pipe:1",
		).Output()
		if err == nil && len(out) > 0 {
			return out
		}
	}
	return nil
}
