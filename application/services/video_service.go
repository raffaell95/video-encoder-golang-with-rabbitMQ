package services

import (
	"context"
	"encoder/application/repositories"
	"encoder/application/storage"
	"encoder/domain"
	"io"
	"log"
	"os"
	"os/exec"

	"github.com/minio/minio-go/v7"
)

type VideoService struct {
	Video           *domain.Video
	VideoRepository repositories.VideoRepository
}

func NewVideoService() VideoService {
	return VideoService{}
}

func (v *VideoService) Download(bucketName string) error {

	ctx := context.Background()

	client, err := storage.NewMinioClient()
	if err != nil {
		return err
	}
	
	object, err := client.GetObject(ctx, bucketName, v.Video.FilePath, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer object.Close()

	body, err := io.ReadAll(object)
	if err != nil {
		return err
	}

	f, err := os.Create(os.Getenv("localStoragePath") + "/" + v.Video.ID + ".mp4")
	if err != nil {
		return err
	}

	_, err = f.Write(body)
	if err != nil {
		return err
	}

	defer f.Close()

	log.Printf("video %v has been stored", v.Video.ID)

	return nil
}

func (v *VideoService) Fragment() error {

	err := os.Mkdir(os.Getenv("localStoragePath")+"/"+v.Video.ID, os.ModePerm)
	if err != nil {
		return err
	}

	source := os.Getenv("localStoragePath") + "/" + v.Video.ID + ".mp4"
	target := os.Getenv("localStoragePath") + "/" + v.Video.ID + ".frag"

	cmd := exec.Command("ffmpeg",
        "-i", source,
        "-c", "copy",
        "-f", "mp4",
        "-movflags", "frag_keyframe+empty_moov",
        target,
    )

	output, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}

	printOutput(output)

	return nil
}

func (v *VideoService) Encode() error {
	inputPath := os.Getenv("localStoragePath") + "/" + v.Video.ID + ".mp4"
	outputDir := os.Getenv("localStoragePath") + "/" + v.Video.ID

	// Cria diretório de saída
	err := os.MkdirAll(outputDir, os.ModePerm)
	if err != nil {
		return err
	}

	// FFmpeg arguments para DASH
	// - segmente em chunks de 4s
	// - gera MPD
	cmdArgs := []string{
		"-i", inputPath,               // input
		"-map", "0",                   // map todas as streams
		"-codec:v", "libx264",         // codec de vídeo
		"-codec:a", "aac",             // codec de áudio
		"-f", "dash",                  // formato DASH
		"-seg_duration", "4",          // duração de cada segmento
		outputDir + "/manifest.mpd",   // saída MPD
	}

	cmd := exec.Command("ffmpeg", cmdArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		printOutput(output)
		return err
	}

	printOutput(output)
	return nil
}

func (v *VideoService) Finish() error {
	err := os.Remove(os.Getenv("localStoragePath") + "/" + v.Video.ID + ".mp4")
	if err != nil {
		log.Println("error removing mp4 ", v.Video.ID, ".mp4")
		return err
	}

	err = os.Remove(os.Getenv("localStoragePath") + "/" + v.Video.ID + ".frag")
	if err != nil {
		log.Println("error removing frag ", v.Video.ID, ".mp4")
		return err
	}

	err = os.RemoveAll(os.Getenv("localStoragePath") + "/" + v.Video.ID)
	if err != nil {
		log.Println("error removing mp4 ", v.Video.ID, ".mp4")
		return err
	}

	log.Println("files have been removed", v.Video.ID)

	return nil
}

func (v *VideoService) InsertVideo() error {
	_, err := v.VideoRepository.Insert(v.Video)
	if err != nil {
		return err
	}

	return nil
}

func printOutput(output []byte) {
	if len(output) > 0 {
		log.Printf("======> Output: %s\n", string(output))
	}
}
