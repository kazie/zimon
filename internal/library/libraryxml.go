package library

import (
	"context"
	"encoding/xml"
	"os"

	"github.com/kazie/zimon/internal/catalog"
	"github.com/kazie/zimon/internal/config"
)

// libraryXML is the library format kiwix-serve 3 reads with --library.
type libraryXML struct {
	XMLName xml.Name  `xml:"library"`
	Version string    `xml:"version,attr"`
	Books   []bookXML `xml:"book"`
}

type bookXML struct {
	ID           string `xml:"id,attr"`
	Path         string `xml:"path,attr"`
	Title        string `xml:"title,attr,omitempty"`
	Description  string `xml:"description,attr,omitempty"`
	Language     string `xml:"language,attr,omitempty"`
	Creator      string `xml:"creator,attr,omitempty"`
	Publisher    string `xml:"publisher,attr,omitempty"`
	Name         string `xml:"name,attr,omitempty"`
	Flavour      string `xml:"flavour,attr,omitempty"`
	Tags         string `xml:"tags,attr,omitempty"`
	Date         string `xml:"date,attr,omitempty"`
	ArticleCount int64  `xml:"articleCount,attr,omitempty"`
	MediaCount   int64  `xml:"mediaCount,attr,omitempty"`
	Size         int64  `xml:"size,attr,omitempty"` // KiB
}

// renderLibraryXML renders library.xml for the active files, leaving out the
// keys in skip. Paths are relative to the library dir, where library.xml lives.
func (m *Manager) renderLibraryXML(ctx context.Context, skip map[catalog.Key]bool) ([]byte, error) {
	files, err := m.Store.ActiveFiles(ctx)
	if err != nil {
		return nil, err
	}
	lib := libraryXML{Version: "20110515"}
	for _, f := range files {
		if skip[f.Key()] {
			continue
		}
		lib.Books = append(lib.Books, bookXML{
			ID: f.ZimUUID, Path: f.Path, Title: f.Title, Description: f.Summary, Language: f.Language,
			Creator: f.Creator, Publisher: f.Publisher, Name: f.Name, Flavour: f.Flavour, Tags: f.Tags,
			Date: f.Date, ArticleCount: f.ArticleCount, MediaCount: f.MediaCount, Size: (f.Size + 1023) / 1024,
		})
	}
	return marshalLibrary(lib)
}

// The OPDS feed kiwix-serve 4 reads in place of library.xml.
type libraryOPDS struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	DC      string      `xml:"xmlns:dc,attr"`
	Books   []entryOPDS `xml:"entry"`
}

type entryOPDS struct {
	ID           string   `xml:"id"`
	Title        string   `xml:"title,omitempty"`
	Summary      string   `xml:"summary,omitempty"`
	Language     string   `xml:"language,omitempty"`
	Name         string   `xml:"name,omitempty"`
	Flavour      string   `xml:"flavour,omitempty"`
	Tags         string   `xml:"tags,omitempty"`
	ArticleCount int64    `xml:"articleCount,omitempty"`
	MediaCount   int64    `xml:"mediaCount,omitempty"`
	Creator      string   `xml:"author>name,omitempty"`
	Publisher    string   `xml:"publisher>name,omitempty"`
	Date         string   `xml:"dc:issued,omitempty"`
	Link         linkOPDS `xml:"link"`
}

type linkOPDS struct {
	Rel    string `xml:"rel,attr"`
	Href   string `xml:"href,attr"`
	Type   string `xml:"type,attr"`
	Length int64  `xml:"length,attr,omitempty"` // bytes
}

// renderLibraryOPDS renders library.opds, listing what renderLibraryXML does.
func (m *Manager) renderLibraryOPDS(ctx context.Context, skip map[catalog.Key]bool) ([]byte, error) {
	files, err := m.Store.ActiveFiles(ctx)
	if err != nil {
		return nil, err
	}
	lib := libraryOPDS{DC: "http://purl.org/dc/terms/"}
	for _, f := range files {
		if skip[f.Key()] {
			continue
		}
		lib.Books = append(lib.Books, entryOPDS{
			ID: "urn:uuid:" + f.ZimUUID, Title: f.Title, Summary: f.Summary, Language: f.Language,
			Name: f.Name, Flavour: f.Flavour, Tags: f.Tags, ArticleCount: f.ArticleCount, MediaCount: f.MediaCount,
			Creator: f.Creator, Publisher: f.Publisher, Date: f.Date,
			Link: linkOPDS{Rel: "http://opds-spec.org/acquisition/open-access", Href: f.Path, Type: "application/x-zim", Length: f.Size},
		})
	}
	return marshalLibrary(lib)
}

func marshalLibrary(lib any) ([]byte, error) {
	out, err := xml.MarshalIndent(lib, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(out, '\n')...), nil
}

// libraryFile is one of the two library files: kiwix-serve 3 reads only
// library.xml and kiwix-serve 4 only OPDS, so zimon keeps both.
type libraryFile struct {
	path   string
	render func(context.Context, map[catalog.Key]bool) ([]byte, error)
}

func (m *Manager) libraryFiles() []libraryFile {
	return []libraryFile{
		{m.Cfg.LibraryXMLPath(), m.renderLibraryXML},
		{m.Cfg.LibraryOPDSPath(), m.renderLibraryOPDS},
	}
}

// EnsureLibrary writes the library files that do not exist. Every command
// that changes the library keeps them current (under the state lock), so a
// reader like `zimon serve` must not overwrite them with a possibly older view.
func (m *Manager) EnsureLibrary(ctx context.Context) error {
	m.xmlMu.Lock()
	defer m.xmlMu.Unlock()
	for _, f := range m.libraryFiles() {
		if _, err := os.Stat(f.path); err == nil {
			continue
		}
		if err := f.write(ctx, nil); err != nil {
			return err
		}
	}
	return nil
}

// LibraryMatches reports whether the library files list what the database
// has, as the next write would. A missing file is os.ErrNotExist.
func (m *Manager) LibraryMatches(ctx context.Context) (bool, error) {
	for _, f := range m.libraryFiles() {
		have, err := os.ReadFile(f.path)
		if err != nil {
			return false, err
		}
		want, err := f.render(ctx, nil)
		if err != nil || string(have) != string(want) {
			return false, err
		}
	}
	return true, nil
}

// WriteLibrary rewrites the library files, each atomically, so kiwix-serve
// --monitorLibrary never reads half a file.
func (m *Manager) WriteLibrary(ctx context.Context) error { return m.writeLibrary(ctx, nil) }

func (m *Manager) writeLibrary(ctx context.Context, skip map[catalog.Key]bool) error {
	m.xmlMu.Lock()
	defer m.xmlMu.Unlock()
	for _, f := range m.libraryFiles() {
		if err := f.write(ctx, skip); err != nil {
			return err
		}
	}
	return nil
}

func (f libraryFile) write(ctx context.Context, skip map[catalog.Key]bool) error {
	data, err := f.render(ctx, skip)
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(f.path); err == nil && string(old) == string(data) {
		return nil // unchanged; don't wake kiwix-serve
	}
	return config.WriteFileAtomic(f.path, data, 0o644)
}
