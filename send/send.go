package send

import (
	"fmt"
	"net"
	"os"
	"log"
	"github.com/BlueEeyore/Data-Transfer-Project.git/file"
	"github.com/BlueEeyore/Data-Transfer-Project.git/progress"
	"encoding/json"
	"encoding/binary"
	"io"
	"bytes"
	"strings"
)

const Kilobyte = 1024

// the size of the chunks written to connection at a time
const ChunkSize = 32*1024

func SendFile(network, address, inpFile string) {
	// initialise a listener to address
	ln, err := net.Listen(network, address)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	// read file bytes of inpFile
	srcBytes, err := os.ReadFile(inpFile)
	if err != nil {
		log.Fatal(err)
	}

	// initialise file header type
	fh := file.NewFileHeader(inpFile, int64(len(srcBytes)))

	// convert file header to json
	jfh, err := json.Marshal(fh)
	if err != nil {
		log.Fatal(err)
	}

	// get the size of the file header to send first
	fhSize := uint32(len(jfh))

	// wait until someone dials and accept it
	conn, err := ln.Accept()
	if err != nil {
		log.Fatal(err)
	}

	// write json bytes to connection
	_, err = writeToConn(conn, fhSize, jfh, srcBytes)
	if err != nil {
		log.Fatalln("failed to write bytes to connection", err)
	}
}


func writeToConn(conn net.Conn, fhSize uint32, jfh []byte, srcBytes []byte) (int64, error) {
	// wrap connection in progress writer type (defined at top of module)
	progressConn := progress.ProgressWriter{
		Writer: conn,
		Written: 0,
		Total: int64(len(srcBytes)),
	}

	// write file header size to connection
	err := binary.Write(conn, binary.BigEndian, fhSize)

	// write file header to connection
	_, err = conn.Write(jfh)

	// write file to connection, printing progress
	written, err := io.Copy(&progressConn, bytes.NewReader(srcBytes))

	return written, err
}
