package tags

import (
	"github.com/bogem/id3v2"
)

type Info struct {
	Artist string
	Album  string
	Title  string
}

func Read(filePath string) (*Info, error) {
	tag, err := id3v2.Open(filePath, id3v2.Options{Parse: true})
	if err != nil {
		return nil, err
	}
	defer tag.Close()

	return &Info{
		Artist: tag.Artist(),
		Album:  tag.Album(),
		Title:  tag.Title(),
	}, nil
}

func Write(filePath string, info *Info) error {
	tag, err := id3v2.Open(filePath, id3v2.Options{Parse: true})
	if err != nil {
		return err
	}
	defer tag.Close()

	tag.SetArtist(info.Artist)
	tag.SetAlbum(info.Album)
	tag.SetTitle(info.Title)

	return tag.Save()
}
