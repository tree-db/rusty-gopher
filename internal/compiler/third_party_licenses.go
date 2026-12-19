package compiler

import "example.invalid/go2rust/licenses"

var go1263License, go1263Patents = licenses.Go1263()

func (c *Compiler) emitGo1263Licenses() {
	c.files["LICENSE-Go"], c.files["PATENTS-Go"] = go1263License, go1263Patents
}
