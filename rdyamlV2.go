// test program to read yaml file

package main

import (
	"os"
	"log"
	"fmt"

	"github.com/goccy/go-yaml"
)

type imgInfo struct {
	Filnam string `yaml:"Name"`
	Format string `yaml:"Format"`
	Width int `yaml:"w"`
	Height int `yaml:"h"`
}

type imgFil struct {
	ImgDir string `yaml:"imgDir"`
	Files []imgInfo `yaml:"files"`
}

func main() {

	var imgInfo imgFil

	imgSl, err := os.ReadFile("yaml/test.yaml")
	if err != nil {log.Fatalf("yaml File: %v\n",err)}
	fmt.Printf("imgSl\n%s", imgSl)

	err = yaml.Unmarshal(imgSl, &imgInfo)
	if err != nil {log.Fatalf("error -- unmarshal: %v\n", err)}
	fmt.Printf("imgDir: %s\n",imgInfo.ImgDir)
	fmt.Printf("imgFiles: %d\n",len(imgInfo.Files))

	for i:=0; i<len(imgInfo.Files); i++ {
		info := imgInfo.Files[i]
		fmt.Printf(" -%d: file: %s %s w: %d h: %d\n",i+1, info.Filnam, info.Format, info.Width, info.Height)
	}
	fmt.Println("success!")
}
