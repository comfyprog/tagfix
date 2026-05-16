package main

import "github.com/comfyprog/tagfix/pkg/tags"

type entry struct {
	name  string
	isDir bool
	isMp3 bool
	info  *tags.Info
}

type bulkEntry struct {
	filename string
	filePath string
	fixed    *tags.Info
	original *tags.Info
}

type modalState struct {
	bulkMode    bool
	filePath    string
	filename    string
	currentTags *tags.Info
	fixedTags   *tags.Info
	bulkEntries []bulkEntry
	err         string
	fixArtist   bool
	fixAlbum    bool
	fixTitle    bool
	fixFocus    int
}

type loadDirMsg struct {
	entries []entry
	err     error
}

type saveResultMsg struct {
	err      error
	bulkMode bool
}

type model struct {
	cwd      string
	entries  []entry
	cursor   int
	offset   int
	width    int
	height   int
	modal    *modalState
	err      error
	loading  bool
	selected map[int]struct{}
	prevDir  string
}
