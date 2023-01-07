// Sample usage:
// ./socp -p 10000 -i ~/Downloads/ubuntu-14.04-desktop-amd64.iso -o ~/Desktop/ubuntu.iso
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"os"
	"strconv"
)

func gzipWrite(w io.Writer, data []byte) error {
	gw, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	defer gw.Close()
	gw.Write(data)
	return err
}

func gunzipWrite(w io.Writer, data []byte) error {
	gr, err := gzip.NewReader(bytes.NewBuffer(data))
	defer gr.Close()
	data, err = ioutil.ReadAll(gr)
	if err != nil {
		return err
	}
	w.Write(data)
	return nil
}

func copyGzipFile() {
	s := "some data"
	fmt.Println("original:\t", s)

	var buf bytes.Buffer
	err := gzipWrite(&buf, []byte(s))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("compressed:\t", buf.String())

	var buf2 bytes.Buffer
	err = gunzipWrite(&buf2, buf.Bytes())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("decompressed:\t", buf2.String())
}

func copyServerFile() {
	targetFileName := flag.String("o", "", "Target file path")
	sourceFileName := flag.String("i", "", "Source file path")
	portPtr := flag.Int("p", 9999, "Operating port")

	flag.Parse()

	if _, err := os.Stat(*sourceFileName); err != nil {
		fmt.Println("Input file does not exist or cannot be read.")
		return
	}
	if _, err := os.Stat(*targetFileName); err == nil {
		fmt.Println("Target file already exists, won't overwrite.")
		return
	}
	portStr := strconv.Itoa(*portPtr)

	done := make(chan string)
	defer close(done)
	listen := make(chan bool)
	defer close(listen)

	go func() {
		outputFile, err := os.Create(*targetFileName)
		if err != nil {
			fmt.Println(err)
		}
		defer outputFile.Close()
		fileWriter := bufio.NewWriter(outputFile)

		serverListener, err := net.Listen("tcp", ":"+portStr)
		if err != nil {
			fmt.Println(err)
		}
		defer serverListener.Close()

		listen <- true

		serverConn, err := serverListener.Accept()
		if err != nil {
			fmt.Println(err)
		}
		defer serverConn.Close()
		serverConnReader := bufio.NewReader(serverConn)

		io.Copy(fileWriter, serverConnReader)
		fileWriter.Flush()
		outputFile.Sync()

		done <- "Writer"
	}()

	<-listen

	go func() {
		inputFile, err := os.Open(*sourceFileName)
		if err != nil {
			fmt.Println(err)
		}
		defer inputFile.Close()
		fileReader := bufio.NewReader(inputFile)

		clientConn, err := net.Dial("tcp", ":"+portStr)
		if err != nil {
			fmt.Println(err)
		}
		defer clientConn.Close()
		clientConnWriter := bufio.NewWriter(clientConn)

		io.Copy(clientConnWriter, fileReader)
		clientConnWriter.Flush()

		done <- "Reader"
	}()

	for i := 0; i < 2; i++ {
		fmt.Println("Done: " + <-done)
	}
}

func main() {
	// copyServerFile()
	copyGzipFile()
}
