package progress

import (
	"io"
	"strings"
	"fmt"
)

type ProgressWriter struct {
	Writer io.Writer
	Written int64
	Total int64
}

func (p *ProgressWriter) Write(bytes []byte) (int, error) {
	nbytes, err := p.Writer.Write(bytes)
	
	p.Written += int64(nbytes)
	printProgress(p.Written, p.Total)

	return nbytes, err
}

func printProgress(written, total int64) {
	percent := float64(written)/float64(total)*100
	barWidth := 30
	completed := int(float64(barWidth) * percent / 100)
	progressBar := strings.Repeat("=", completed) + strings.Repeat(" ", barWidth-completed)
	fmt.Printf("\r[%s] %6.2f%%", progressBar, percent)
}
