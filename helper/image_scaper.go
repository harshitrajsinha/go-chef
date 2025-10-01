package helper

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// Download image from the url to system
func downloadImage(imageUrl string) {

	response, err := http.Get(imageUrl)
	if err != nil {
		panic(err)
	}
	defer response.Body.Close()

	imageName := (strings.Split(imageUrl, "/")[4]) + "-image.jpeg"

	file, err := os.Create("images/" + imageName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	_, err = io.Copy(file, response.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println("Image downloaded successfully!")
	os.Exit(1)
}

func GenerateImage(imageDetail string) {

	imageScraperSite := os.Getenv("IMAGE_SCRAPER_SITE")
	if imageScraperSite == "" {
		log.Println("unable to identify image site")
		return
	}

	ctx, cancel := chromedp.NewContext(
		context.Background(),
		chromedp.WithLogf(log.Printf),
	)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var imgAttributes map[string]string = map[string]string{}
	err := chromedp.Run(ctx,
		chromedp.Navigate(imageScraperSite),                // open image generator site
		chromedp.WaitVisible(`textarea#generate-textarea`), // wait till full page loads

		chromedp.SetValue(`textarea#generate-textarea`, imageDetail),

		chromedp.Click(`button#modelSubmitButton`),            // click generate button to generate image
		chromedp.Sleep(10*time.Second),                        // wait for 10 secs
		chromedp.Attributes(`img#main-image`, &imgAttributes), // store <img> attributes in map
	)

	if err != nil {
		log.Fatal("Failed to load page:", err)
	}

	imageUrl, ok := imgAttributes["src"]
	if !ok {
		fmt.Println("image url not found")
	}

	downloadImage(imageUrl)

}
