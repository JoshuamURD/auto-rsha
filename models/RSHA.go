package models

import "io/fs"

type RSHA struct {
	Region   string
	Template *fs.FS
}
