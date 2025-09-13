// imgDimV2 program that reads an image file and retrieves the dimensions
//

package main

import (
	"os"
	"log"
	"fmt"
	"bytes"
	"image"
	_"image/png"
	_"image/jpeg"
//	"image/webp"
	util "github.com/prr123/utility/utilLib"
)


func main() {

    numarg := len(os.Args)
    flags:=[]string{"imgDir","dbg"}

    useStr := " /img=imgfile [/dbg]"
    helpStr := "img dimension parser"

    if numarg > len(flags) +1 {
        fmt.Println("too many arguments in cl!")
        fmt.Println("usage: %s %s\n", os.Args[0], useStr)
        os.Exit(-1)
    }

    if numarg == 1 || (numarg > 1 && os.Args[1] == "help") {
        fmt.Printf("help: %s %s\n", os.Args[0], helpStr)
        fmt.Printf("usage is: %s %s\n", os.Args[0], useStr)
        os.Exit(1)
    }

    flagMap, err := util.ParseFlags(os.Args, flags)
    if err != nil {log.Fatalf("util.ParseFlags: %v\n", err)}

    dbg:= false
    _, ok := flagMap["dbg"]
    if ok {dbg = true}

    imgFilStr := ""
    hval, ok := flagMap["imgDir"]
    if !ok {
        log.Fatalf("error -- no img Flag!\n")
    } else {
        if hval.(string) == "none" {log.Fatalf("error -- no img folder name provided!\n")}
        imgFilStr = hval.(string)
    }


//    htmlFilnam := "html/" + htmlFilStr + ".html"
	imgDir := os.Getenv("imgDir")
	if len(imgDir) == 0 {imgDir = imgFilStr}

	inf, err := os.Stat(imgDir)
	if err != nil {log.Fatalf("error -- imgDir stat: %v\n", err)}

	if !inf.IsDir() {log.Fatalf("error -- imgDir is not a folder!\n")}

	files, err := os.ReadDir(imgDir)
	if err != nil {log.Fatalf("error -- read imgDir: %v\n", err)}

	if dbg {
		for i:=0; i<len(files); i++ {
			file := files[i]
			fmt.Printf("dbg -- %d: name: %s dir: %t\n", i+1, file.Name(), file.IsDir())
		}
	}

//	var imgfiles []string

	_, err = os.Stat("yaml")
	if err != nil {log.Fatalf("error -- yamlDir stat: %v\n", err)}

	out, err := os.Create("yaml/test.yaml")
	if err != nil {log.Fatalf("error -- creating yaml file: %v\n", err)}
	defer out.Close()

	out.WriteString("---\n")
	fmt.Fprintf(out,"imgDir: %s\nfiles:\n",imgDir)


	for i:=0; i<len(files); i++ {
		if files[i].IsDir() {continue}
		imgSl := []byte(files[i].Name())
		idx := bytes.LastIndexByte(imgSl, '.')
		if idx < 0 {continue}
		isImg:= true
		imgTyp :=""
		switch string(imgSl[idx:]) {
		case ".jpg", ".jpeg":
			imgTyp="jpg"
		case ".png":
			imgTyp="png"
		default:
			isImg = false
		}
		if !isImg {continue}

		imgFilnam := imgDir + "/" + string(imgSl)
	    imgFil,err := os.Open(string(imgFilnam))
	    defer imgFil.Close()
    	if err != nil {log.Fatalf("error opening imgFile: %v\n", err)}

		img, format, err := image.Decode(imgFil)
//	_, format, err := image.Decode(imgFil)
	    if err != nil {log.Fatalf("error decoding imgFile: %v\n", err)}
		bounds := img.Bounds()
		w := bounds.Dx()
		h := bounds.Dy()

		if dbg {
			fmt.Printf("Name: %s Type: %s Format: %s w: %d h: %d\n", string(imgSl),imgTyp, format, w, h)
		}

		fmt.Fprintf(out,"  - Name: %s\n    Format: %s\n    w: %d\n    h: %d\n", string(imgSl), imgTyp, w, h)

	}

	fmt.Println("success!")
}
