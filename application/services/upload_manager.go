package services

import (
	"context"
	"encoder/application/storage"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/minio/minio-go/v7"
)

type VideoUpload struct {
	Paths 			[]string
	VideoPath 		string
	OutputBucket 	string
	Errors 			[]string
}

func NewVideoUpload() *VideoUpload{
	return &VideoUpload{}
}

func (vu *VideoUpload) UploadObject(objectPath string, client *minio.Client, ctx context.Context) error {

	// remove prefixo localStoragePath
	path := strings.Split(objectPath, os.Getenv("localStoragePath")+"/")

	fileName := path[1]

	f, err := os.Open(objectPath)
	if err != nil {
		return err
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		return err
	}

	// upload para MinIO
	_, err = client.PutObject(
		ctx,
		vu.OutputBucket,
		fileName,
		f,
		fileInfo.Size(),
		minio.PutObjectOptions{
			ContentType: "video/mp4",
		},
	)

	if err != nil {
		return err
	}

	return nil
}

func (vu *VideoUpload) loadPaths() error{
	err := filepath.Walk(vu.VideoPath, func(path string, info os.FileInfo, err error) error {

		if !info.IsDir() {
			vu.Paths = append(vu.Paths, path)
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}

func (vu *VideoUpload) ProcessUpload(concurrency int, doneUpload chan string) error {
	in := make(chan int, runtime.NumCPU())
	returnChannel := make(chan string)

	err := vu.loadPaths()
	if err != nil {
		return err
	}

	uploadClient, ctx, err := getClientUpload()
	if err != nil {
		return err
	}

	for process := 0; process < concurrency; process++ {
		go vu.uploadWorker(in, returnChannel, uploadClient, ctx)
	}

	go func ()  {
		for x := 0; x < len(vu.Paths); x++ {
			in <- x
		}

		close(in)
	}()

	for r := range returnChannel {
		if r != "" {
			doneUpload <- r
			break
		}
	}

	return nil
}

func (vu *VideoUpload) uploadWorker(in chan int, returnChannel chan string, uploadClient *minio.Client, ctx context.Context) {
	for x := range in {
		err := vu.UploadObject(vu.Paths[x], uploadClient, ctx)
		if err != nil {
			vu.Errors = append(vu.Errors, vu.Paths[x])
			log.Printf("error during the upload: %v. Error: %v", vu.Paths[x], err)
			returnChannel <- vu.Paths[x] + " - Error during upload"
		} 
		
		returnChannel <- ""
		
	}

	returnChannel <- "upload completed"
}

func getClientUpload() (*minio.Client, context.Context, error) {
	ctx := context.Background()
	
	client, err := storage.NewMinioClient()
	if err != nil {
		return nil, nil, err
	}

	return client, ctx, nil
}