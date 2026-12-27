// Copyright 2026
// license that can be found in the LICENSE file.

package content

// Document, spreadsheet, presentation, and calendar MIME content types.
const (
	TypeDocWord    ContentType = "application/msword"
	TypeDocWordX   ContentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	TypeDocOpenDoc ContentType = "application/vnd.oasis.opendocument.presentation"
	TypeDocRTF     ContentType = "application/rtf"

	TypeDocExcel        ContentType = "application/vnd.ms-excel"
	TypeDocExcelX       ContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	TypeDocOpenDocSheet ContentType = "application/vnd.oasis.opendocument.spreadsheet"

	TypeDocPowerPoint     ContentType = "application/vnd.ms-powerpoint"
	TypeDocPowerPointX    ContentType = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	TypeDocOpenDocPresent ContentType = "application/vnd.oasis.opendocument.presentation"

	TypeDocVisio ContentType = "application/vnd.visio"

	TypeDocPDF          ContentType = "application/pdf"
	TypeDocMD           ContentType = "text/markdown"
	TypeDocEPUB         ContentType = "application/epub+zip"
	TypeDocAmazonKindle ContentType = "application/vnd.amazon.ebook"

	TypeCalendarApple = "text/calendar"
)
