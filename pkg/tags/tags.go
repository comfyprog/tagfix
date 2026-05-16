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
	defer original.Close()

	existingFrames, audioStart, version := readExistingFrames(original)

	tagBytes := buildTag(info, existingFrames, version)

	tmpPath := filePath + ".tagfix-tmp"
	tmp, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("cannot create temp file: %w", err)
	}

	if _, err := tmp.Write(tagBytes); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("cannot write tag: %w", err)
	}

	if _, err := original.Seek(audioStart, io.SeekStart); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("cannot seek audio data: %w", err)
	}

	if _, err := io.Copy(tmp, original); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("cannot copy audio data: %w", err)
	}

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

func readExistingFrames(r io.ReadSeeker) (keptFrameBytes []byte, audioStart int64, version byte) {
	var header [10]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, 0, 4
	}
	if string(header[:3]) != "ID3" {
		if _, err := r.Seek(0, io.SeekStart); err != nil {
			return nil, 0, 4
		}
		return nil, 0, 4
	}

	version = header[3]

	tagSize := decodeSynchSafe(header[6:10])
	if tagSize < 0 {
		return nil, 0, version
	}

	frameData := make([]byte, tagSize)
	if _, err := io.ReadFull(r, frameData); err != nil {
		return nil, 0, version
	}

	pos := 0
	for pos+10 <= len(frameData) {
		if frameData[pos] == 0 {
			break
		}
		var fsize int
		if version >= 4 {
			fsize = decodeSynchSafe(frameData[pos+4 : pos+8])
		} else {
			fsize = int(frameData[pos+4])<<24 | int(frameData[pos+5])<<16 | int(frameData[pos+6])<<8 | int(frameData[pos+7])
		}
		if fsize < 0 || pos+10+fsize > len(frameData) {
			break
		}
		id := string(frameData[pos : pos+4])
		if id != "TPE1" && id != "TALB" && id != "TIT2" {
			keptFrameBytes = append(keptFrameBytes, frameData[pos:pos+10+fsize]...)
		}
		pos += 10 + fsize
	}

	return keptFrameBytes, int64(10 + tagSize), version
}

func buildTag(info *Info, existingFrames []byte, version byte) []byte {
	var framesBuf bytes.Buffer
	framesBuf.Write(existingFrames)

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
		if version >= 4 {
			writeSynchSafe(&framesBuf, len(f[1])+2)
		} else {
			writeBigEndian(&framesBuf, len(f[1])+2)
		}
		framesBuf.WriteByte(0)
		framesBuf.WriteByte(0)
		framesBuf.WriteByte(0x03)
		framesBuf.WriteString(f[1])
		framesBuf.WriteByte(0x00)
	}

	frameData := framesBuf.Bytes()

	header := make([]byte, 10)
	copy(header[:3], "ID3")
	header[3] = version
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

func writeBigEndian(w *bytes.Buffer, size int) {
	w.WriteByte(byte((size >> 24) & 0xFF))
	w.WriteByte(byte((size >> 16) & 0xFF))
	w.WriteByte(byte((size >> 8) & 0xFF))
	w.WriteByte(byte(size & 0xFF))
}

func decodeSynchSafe(b []byte) int {
	return int(b[0])<<21 | int(b[1])<<14 | int(b[2])<<7 | int(b[3])
}

func writeSynchSafe(w *bytes.Buffer, size int) {
	w.WriteByte(byte((size >> 21) & 0x7F))
	w.WriteByte(byte((size >> 14) & 0x7F))
	w.WriteByte(byte((size >> 7) & 0x7F))
	w.WriteByte(byte(size & 0x7F))
}
