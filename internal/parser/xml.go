package parser

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// FileEntry represents a single <file> element inside a context snapshot.
type FileEntry struct {
	Path     string
	Language string
	Tokens   int
	Content  string
}

// Snapshot holds the parsed data from a <project_context> XML document.
type Snapshot struct {
	Configuration string
	DirectoryTree string
	Files         []FileEntry
}

// Parse reads a <project_context> XML stream and extracts configuration,
// directory tree, and file entries while safely handling split CDATA markers.
func Parse(r io.Reader) (*Snapshot, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read xml input: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("empty xml input")
	}

	// Repair split CDATA sequences (]]]]><![CDATA[>) before tokenizing.
	normalized := bytes.ReplaceAll(raw, []byte("]]]]><![CDATA[>"), []byte("]]]]]]><![CDATA[>"))

	dec := xml.NewDecoder(bytes.NewReader(normalized))
	snap := &Snapshot{}

	var (
		inFile      bool
		currentFile FileEntry
		contentBuf  strings.Builder
		captureTag  string
		captureBuf  strings.Builder
	)

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "file":
				inFile = true
				currentFile = FileEntry{}
				contentBuf.Reset()
				for _, attr := range t.Attr {
					switch attr.Name.Local {
					case "path":
						currentFile.Path = attr.Value
					case "language":
						currentFile.Language = attr.Value
					case "tokens":
						fmt.Sscanf(attr.Value, "%d", &currentFile.Tokens)
					}
				}
			case "configuration", "directory_tree":
				captureTag = t.Name.Local
				captureBuf.Reset()
			}

		case xml.CharData:
			if inFile {
				contentBuf.Write(t)
			} else if captureTag != "" {
				captureBuf.Write(t)
			}

		case xml.EndElement:
			switch t.Name.Local {
			case "file":
				if inFile {
					currentFile.Content = contentBuf.String()
					if currentFile.Tokens == 0 && len(currentFile.Content) > 0 {
						// Fallback estimate (~4 chars per token) if tokens attribute is omitted.
						currentFile.Tokens = (len(currentFile.Content) + 3) / 4
					}
					snap.Files = append(snap.Files, currentFile)
					inFile = false
				}
			case "configuration":
				if captureTag == "configuration" {
					snap.Configuration = strings.TrimSpace(captureBuf.String())
					captureTag = ""
				}
			case "directory_tree":
				if captureTag == "directory_tree" {
					snap.DirectoryTree = strings.TrimSpace(captureBuf.String())
					captureTag = ""
				}
			}
		}
	}

	return snap, nil
}
