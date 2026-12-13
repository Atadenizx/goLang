package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var AllowedFileExtenstions = []string{".jpg", ".jpeg", ".png"}

func DownloadFile(url, destDir string, workdID int) error {
	filename := filepath.Base(strconv.Itoa(workdID) + url)
	ext := strings.ToLower(filepath.Ext(filename))

	isValid := slices.Contains(AllowedFileExtenstions, ext)

	if !isValid {
		filename += ".jpg"
	}

	filePath := filepath.Join(destDir, filename)

	out, err := os.Create(filePath)

	if err != nil {
		return err
	}

	defer out.Close()

	fmt.Println("Downloading", url)

	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		fmt.Println("Total download time for workId:", workdID, elapsed)
	}()

	res, err := http.Get(url)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status %s", res.Status)
	}

	_, err = io.Copy(out, res.Body)
	if err != nil {
		return err
	}

	return nil
}

func ConcurrentDownloader(urls []string, destDir string, ch chan<- string) {
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Add(1)

		go func(url string, workerID int) {
			defer wg.Done()

			err := DownloadFile(url, destDir, workerID)

			if err != nil {
				ch <- fmt.Sprintf("Worker %d failed: %v", workerID, err)
				return
			}

			ch <- fmt.Sprintf("Worker %d completed successfully", workerID)
		}(url, i+1)
	}

	wg.Wait()

	close(ch)
}

func main() {
	urls := []string{"https://www.adobe.com/creativecloud/photography/discover/media_131179edca5f92db203e2b78cb8a308605afbc958.png?width=750&format=png&optimize=medium", "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTAXpy5RLxvDnh9Y87UQGmcjOlk2glqVl2Bq7vlH3y57jDbo_1GcBDhjkTq&s=10"}
	directory := "./"

	doneChan := make(chan string)

	go ConcurrentDownloader(urls, directory, doneChan)

	for result := range doneChan {
		fmt.Println(result)
	}

	log.Println("Done")
}
