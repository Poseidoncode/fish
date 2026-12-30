// SPDX-License-Identifier: Apache-2.0

//go:build (linux || android) && cgo

package main

/*
#cgo linux LDFLAGS: -lGLESv2
#cgo android LDFLAGS: -lGLESv2
#include <GLES2/gl2.h>
#include <stdlib.h>

static GLuint compile(GLenum kind, const char *src) {
	GLuint s = glCreateShader(kind);
	glShaderSource(s, 1, &src, NULL);
	glCompileShader(s);
	GLint ok = 0;
	glGetShaderiv(s, GL_COMPILE_STATUS, &ok);
	if (!ok) {
		glDeleteShader(s);
		return 0;
	}
	return s;
}

static GLuint link(const char *vsrc, const char *fsrc) {
	GLuint vs = compile(GL_VERTEX_SHADER, vsrc);
	GLuint fs = compile(GL_FRAGMENT_SHADER, fsrc);
	if (vs == 0 || fs == 0) {
		return 0;
	}
	GLuint p = glCreateProgram();
	glAttachShader(p, vs);
	glAttachShader(p, fs);
	glBindAttribLocation(p, 0, "pos");
	glLinkProgram(p);
	glDeleteShader(vs);
	glDeleteShader(fs);
	GLint ok = 0;
	glGetProgramiv(p, GL_LINK_STATUS, &ok);
	if (!ok) {
		glDeleteProgram(p);
		return 0;
	}
	return p;
}

// draw fills the bound framebuffer with the picture. Gio puts its own
// state back afterwards.
static void draw(GLuint prog, int w, int h, float zoom, float hue) {
	static const GLfloat tri[] = {-1, -1, 3, -1, -1, 3};
	glUseProgram(prog);
	glUniform2f(glGetUniformLocation(prog, "size"), (GLfloat)w, (GLfloat)h);
	glUniform1f(glGetUniformLocation(prog, "zoom"), zoom);
	glUniform1f(glGetUniformLocation(prog, "hue"), hue);
	glDisable(GL_BLEND);
	glBindBuffer(GL_ARRAY_BUFFER, 0);
	glEnableVertexAttribArray(0);
	glVertexAttribPointer(0, 2, GL_FLOAT, GL_FALSE, 0, tri);
	glDrawArrays(GL_TRIANGLES, 0, 3);
	glDisableVertexAttribArray(0);
}
*/
import "C"

import (
	"log"
	"unsafe"

	"github.com/Poseidoncode/loaves/op/paint"
)

const vertexShader = `
attribute vec2 pos;
void main() { gl_Position = vec4(pos, 0.0, 1.0); }
`

// fragmentShader draws the Mandelbrot set, colored by escape time. The
// framebuffer's first row is the picture's top (CustomTarget.FlipY), so
// y is not turned over.
const fragmentShader = `
precision highp float;
uniform vec2 size;
uniform float zoom;
uniform float hue;

vec3 hsv(float h, float s, float v) {
	vec3 k = clamp(abs(mod(h * 6.0 + vec3(0.0, 4.0, 2.0), 6.0) - 3.0) - 1.0, 0.0, 1.0);
	return v * mix(vec3(1.0), k, s);
}

void main() {
	float scale = 3.0 / (min(size.x, size.y) * zoom);
	vec2 c = (gl_FragCoord.xy - size * 0.5) * scale + vec2(-0.6, 0.0);
	vec2 z = vec2(0.0);
	float n = 0.0;
	for (int i = 0; i < 200; i++) {
		z = vec2(z.x * z.x - z.y * z.y, 2.0 * z.x * z.y) + c;
		if (dot(z, z) > 16.0) break;
		n += 1.0;
	}
	vec3 col = n >= 200.0 ? vec3(0.05) : hsv(hue + n / 64.0, 0.75, 1.0);
	// Colors are linear: the texture keeps them as sRGB.
	gl_FragColor = vec4(pow(col, vec3(2.2)), 1.0);
}
`

// program is the shader, made in the first frame, in the window's
// context.
var program C.GLuint

// drawShader draws the picture into t with OpenGL; other APIs get none.
func drawShader(t paint.CustomTarget, p params) {
	if t.API != "opengl" {
		return
	}
	if program == 0 {
		vs, fs := C.CString(vertexShader), C.CString(fragmentShader)
		defer C.free(unsafe.Pointer(vs))
		defer C.free(unsafe.Pointer(fs))
		if program = C.link(vs, fs); program == 0 {
			log.Print("gpushader: the shader did not compile")
			return
		}
	}
	C.draw(program, C.int(t.Size.X), C.int(t.Size.Y), C.float(p.zoom), C.float(p.hue))
}
