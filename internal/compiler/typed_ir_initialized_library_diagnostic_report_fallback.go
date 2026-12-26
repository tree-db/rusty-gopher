//go:build !go1.25 || !linux || !amd64

package compiler

// Ordinary source translation remains available when the host cannot
// perform the diagnostic-only directory-relative publication.
func typedIRInitializedLibraryDiagnosticWriteReport(parent,destination string,raw []byte)error{
    return errTypedIRInitializedLibraryDiagnosticReportCapability
}
