package receive

import (
	"net"
	"io"
	"log"
	"fmt"
	"os"
	"github.com/BlueEeyore/Data-Transfer-Project.git/file"
	"github.com/BlueEeyore/Data-Transfer-Project.git/progress"
	"encoding/json"
	"encoding/binary"
	"strings"
	"errors"
	"strconv"
)

type ProgressReader struct {
	Reader io.Reader
	Received int64
	Total int64
}

func (p *ProgressReader) Read(buf []byte) (int, error) {
	nBytes, err := p.Reader.Read(buf)

	p.Received += int64(nBytes)
	printProgress(p.Received, p.Total)

	return nBytes, err
}

func printProgress(received, total int64) {
	percent := float64(received)/float64(total)*100
	barWidth := 30
	completed := int(float64(barWidth) * percent / 100)
	progressBar := strings.Repeat("=", completed) + strings.Repeat(" ", barWidth-completed)
	fmt.Printf("\r[%s] %6.2f%%", progressBar, percent)
}

func ReceiveFile(network, address string) {
	// connect to this address
	conn, err := net.Dial(network, address)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	bytesWritten, err := progressRead(conn)
	if err != nil {
		log.Fatalln("failed to read from connection", bytesWritten, "bytes written", err)
	}

	conn.Close()
}

func progressRead(conn net.Conn) (int64, error) {
	// receive first 4 bytes: length of file header
	var fhSize uint32
	err := binary.Read(conn, binary.BigEndian, &fhSize)
	if err != nil {
		return 0, err
	}

	// receive file header
	fhBytes := make([]byte, fhSize)
	_, err = conn.Read(fhBytes)
	if err != nil {
		return 0, err
	}

	var fh file.FileHeader
	err = json.Unmarshal(fhBytes, &fh)
	if err != nil {
		return 0, err
	}

	dstName := uniqueDstName(fh.Name)

	// initialise connection progress reader type
	progressConn := progress.ProgressWriter{
		Reader: conn,
		Received: 0,
		Total: fh.Size,
	}
	
	// create empty file
	dst, err := os.Create(dstName)
	if err != nil {
		return 0, err
	}
	defer dst.Close()

	// receive and store file
	bytesWritten, err := io.CopyN(dst, &progressConn, fh.Size)
	if err != nil {
		return bytesWritten, err
	}

	fmt.Printf("Saved to %v\n", dstName)

	return bytesWritten, err
}

func uniqueDstName(name string) (string) {
	// produce a filename that does not already exist in current directory
	lastPeriod := strings.LastIndex(name, ".")
	dstPrefix := name[:lastPeriod]
	dstName := dstPrefix + name[lastPeriod:]
	i := 0
	for {
		_, err := os.Stat(dstName)
		if errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			log.Fatalln("failed to check for existing file name", err)
		}
		dstName = dstPrefix + strconv.Itoa(i) + name[lastPeriod:]
		i++
	}
	return dstName
}
