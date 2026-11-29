package file

type FileHeader struct {
	Name string
	Size int64
}

func NewFileHeader(name string, size int64) (FileHeader) {
	return FileHeader{Name: name, Size: size}
}

type FileMessage struct {
	Name string
	File []byte
}

func NewFile(name string, f []byte) (FileMessage) {
	return FileMessage{Name: name, File: f}
}
