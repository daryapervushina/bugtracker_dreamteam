package application

var FileTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
	".txt":  "text/plain",
	".log":  "text/plain",
	".json": "application/json",
	".csv":  "text/csv",
}

const MaxFileSize int64 = 20 * 1024 * 1024
