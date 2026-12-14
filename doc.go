// Package pongo2addons provides additional filters for pongo2 that rely on
// third-party libraries and therefore live outside of pongo2 itself.
//
// Importing the package registers its filters with pongo2.DefaultSet:
//
//	import (
//		"github.com/flosch/pongo2/v8"
//
//		_ "github.com/flosch/pongo2-addons"
//	)
//
// Template sets created with pongo2.NewSet start with the built-in filters
// only. Call Register to add the filters to such a set.
package pongo2addons
