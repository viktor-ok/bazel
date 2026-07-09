package main

import "fmt"

func main() {
	fmt.Println("Hello, Bazel! 💚")

	// soruce https://github.com/bazelbuild/examples

	// compilamos con este comando:
	// bazel build //:hello

	// tambien con este comando:
	// bazel run //:hello

	// ejecutamos en la ruta donde se genero el binario
	// ./bazel-bin/hello_/hello
}
