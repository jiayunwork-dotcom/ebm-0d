// Package report loads scenario files, runs the equilibrium and
// step-response analysis, and renders the results as plain text for the
// command line.
//
// A scenario is a small JSON document with the planet parameters, the
// base and step solar constants, and an integration horizon. The
// package owns the boundary between the outside world (file names,
// JSON text, terminal output) and the numeric kernels in the sibling
// packages "ebm" and "transient".
//
// Rendering is deliberately dependency free: everything is produced as
// a string, which keeps the CLI output easy to snapshot-test and easy
// to embed in documentation.
package report
