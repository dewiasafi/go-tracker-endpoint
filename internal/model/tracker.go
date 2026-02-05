package model

type ApiDef struct {
	Endpoint string
	Function string
	File     string
}

type Usage struct {
	Function string
	File     string
}

type ScanResult struct {
	File     string
	Line     int
	Function string
	Content  string
}
