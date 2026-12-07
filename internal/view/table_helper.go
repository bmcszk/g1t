// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bmcszk/g1t/internal/config/data"
	cfgdata "github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/ui"
)

func computeFilename(dumpPath, ns, title, path string) (string, error) {
	now := time.Now().UnixNano()

	dir := dumpPath
	if err := ensureDir(dir); err != nil {
		return "", err
	}

	name := title + "-" + data.SanitizeFileName(path)
	if path == "" {
		name = title
	}

	var fName string
	if ns == cfgdata.ClusterScope {
		fName = fmt.Sprintf(ui.NoNSFmat, name, now)
	} else {
		fName = fmt.Sprintf(ui.FullFmat, name, ns, now)
	}

	return filepath.Join(dir, strings.ToLower(fName)), nil
}

func saveTable(dir, title, path string, mdata *model1.TableData) (string, error) {
	ns := mdata.GetNamespace()
	if ns == cfgdata.BlankNamespace || ns == cfgdata.NamespaceAll || ns == cfgdata.ClusterScope {
		ns = cfgdata.NamespaceAll
	}

	fPath, err := computeFilename(dir, ns, title, path)
	if err != nil {
		return "", err
	}
	slog.Debug("Saving table to disk", slogs.FileName, fPath)

	mod := os.O_CREATE | os.O_WRONLY
	out, err := os.OpenFile(fPath, mod, 0o600)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := out.Close(); err != nil {
			slog.Error("Closing file failed",
				slogs.Path, fPath,
				slogs.Error, err,
			)
		}
	}()

	w := csv.NewWriter(out)
	_ = w.Write(mdata.ColumnNames(true))

	mdata.RowsRange(func(_ int, re model1.RowEvent) bool {
		_ = w.Write(re.Row.Fields)
		return true
	})
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}

	return fPath, nil
}
