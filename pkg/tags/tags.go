package tags

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/dhowden/tag"
)

type Info struct {
	Artist string
	Album  string
	Title  string
}

func Read(filePath string) (*Info, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	m, err := tag.ReadFrom(f)
	if err == nil {
		return &Info{
			Artist: m.Artist(),
			Album:  m.Album(),
			Title:  m.Title(),
		}, nil
	}

	return nil, err
}

func Write(filePath string, info *Info) error {
	original, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("cannot open file for reading: %w", err)
	}

	tagBytes := buildID3v2Tag(info)

	tmpPath := filePath + ".tagfix-tmp"
	tmp, err := os.Create(tmpPath)
	if err != nil {
		original.Close()
		return fmt.Errorf("cannot create temp file: %w", err)
	}

	if _, err := tmp.Write(tagBytes); err != nil {
		original.Close()
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("cannot write tag: %w", err)
	}

	if _, err := io.Copy(tmp, original); err != nil {
		original.Close()
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("cannot copy audio data: %w", err)
	}
	original.Close()

	origStat, err := os.Stat(filePath)
	if err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	tmp.Close()

	if err := os.Chmod(tmpPath, origStat.Mode()); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("cannot set permissions: %w", err)
	}

	if err := os.Rename(tmpPath, filePath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("cannot replace original file: %w", err)
	}

	return nil
}

func buildID3v2Tag(info *Info) []byte {
	var framesBuf bytes.Buffer

	frames := [][2]string{
		{"TPE1", info.Artist},
		{"TALB", info.Album},
		{"TIT2", info.Title},
	}
	for _, f := range frames {
		if f[1] == "" {
			continue
		}
		framesBuf.WriteString(f[0])
		writeSynchSafe(&framesBuf, len(f[1])+2)
		framesBuf.WriteByte(0)
		framesBuf.WriteByte(0)
		framesBuf.WriteByte(0x03)
		framesBuf.WriteString(f[1])
		framesBuf.WriteByte(0x00)
	}

	frameData := framesBuf.Bytes()

	header := make([]byte, 10)
	copy(header[:3], "ID3")
	header[3] = 4
	header[4] = 0
	header[5] = 0
	header[6] = byte((len(frameData) >> 21) & 0x7F)
	header[7] = byte((len(frameData) >> 14) & 0x7F)
	header[8] = byte((len(frameData) >> 7) & 0x7F)
	header[9] = byte(len(frameData) & 0x7F)

	result := make([]byte, 0, 10+len(frameData))
	result = append(result, header...)
	result = append(result, frameData...)
	return result
}

func writeSynchSafe(w *bytes.Buffer, size int) {
	w.WriteByte(byte((size >> 21) & 0x7F))
	w.WriteByte(byte((size >> 14) & 0x7F))
	w.WriteByte(byte((size >> 7) & 0x7F))
	w.WriteByte(byte(size & 0x7F))
}
