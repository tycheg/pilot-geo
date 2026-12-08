// Package native is the Go side of the pilot's two native modules (compiler
// plan 0030, RFC §15.7): Earth, distances and bearings on a spherical
// Earth, and H3, the hexagonal grid of Uber's H3.
//
// A binary links both by importing the package: a distribution's manifest
// lists it among its plugins, or reasonr-build --host builds it as a
// plugin.
package native
