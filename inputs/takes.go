package inputs

import (
	"context"
	"slices"
	"strings"

	"github.com/epistemer/ui/forms"
)

// invite says what an upload field's drop area is for.
func (f FieldSpec) invite(ctx context.Context) string {
	if k := f.c.Kind(); k == forms.KindFiles || k == forms.KindUploads {
		return uploadInviteMany.T(ctx)
	}
	return uploadInvite.T(ctx)
}

// takes says which files an upload field accepts and how large one may be, from
// its rules, or "" when it takes any. So nobody learns it from a refusal.
func (f FieldSpec) takes(ctx context.Context) string {
	var out []string
	if kinds := fileKinds(ctx, f.fileAttr("accept")); kinds != "" {
		out = append(out, kinds)
	}
	if size := f.maxFileSize(); size != "" {
		out = append(out, uploadUpTo.T(ctx, size))
	}
	return strings.Join(out, ". ")
}

func (f FieldSpec) fileAttr(name string) string {
	last := ""
	for k, v := range f.c.Attrs() {
		if k == name {
			last = v
		}
	}
	return last
}

// kindNames are the media types whose own name nobody uses.
var kindNames = map[string]string{
	"image/jpeg":                    "JPG",
	"text/plain":                    "TXT",
	"text/markdown":                 "MD",
	"application/msword":            "DOC",
	"application/vnd.ms-excel":      "XLS",
	"application/vnd.ms-powerpoint": "PPT",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   "DOCX",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         "XLSX",
	"application/vnd.openxmlformats-officedocument.presentationml.presentation": "PPTX",
}

// fileKinds is an accept attribute as somebody would say it: "PNG, JPG, PDF".
func fileKinds(ctx context.Context, accept string) string {
	var out []string
	for t := range strings.SplitSeq(accept, ",") {
		t, _, _ = strings.Cut(strings.ToLower(strings.TrimSpace(t)), ";")
		name, known := kindNames[t]
		switch major, minor, media := strings.Cut(t, "/"); {
		case known:
		case strings.HasPrefix(t, "."):
			name = strings.ToUpper(t[1:])
		case !media, t == "*/*":
			continue
		case minor == "*":
			name = major
			if k, ok := uploadKinds[major]; ok {
				name = k.T(ctx)
			}
		default:
			// "svg+xml" is SVG, "x-tar" TAR and "vnd.rar" RAR.
			minor, _, _ = strings.Cut(minor, "+")
			minor = strings.TrimPrefix(minor, "x-")
			name = strings.ToUpper(minor[strings.LastIndexByte(minor, '.')+1:])
		}
		if name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return strings.Join(out, ", ")
}
