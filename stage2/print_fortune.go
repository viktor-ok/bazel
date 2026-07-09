package main

import (
	"fmt"

	"github.com/viktor-ok/bazel_tutorial/stage2/fortune"
)

func main() {
	fmt.Println(fortune.Get())
}

// primero compilamos el package fortune:
// $ bazel build //fortune

// despues compilamos el package print_fortune:
// bazel build //:print_fortune
// bazel run //:print_fortune

// por ultimo, ejecutamos el programa.
// esta es la ruta donde se genero el binario
// para print_fortune el cual hereda o hace uso del binario
// generado anteriormente por fortune:
// ./bazel-bin/print_fortune_/print_fortune
