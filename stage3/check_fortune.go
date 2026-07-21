package main

import (
	"fmt"

	"github.com/viktor-ok/bazel_tutorial/stage3/fortuna"
)

func main() {
	// fmt.Println(fortune.Get())
	fmt.Println(fortuna.Get())
}

// primero compilamos el package fortuna:
// $ bazel build //fortuna

// despues compilamos el package check_fortuna:
// $ bazel build //:my_fortuna

// este comando ejecuta el codigo directamente
// sin necesitar compilarlo
// $ bazel run //:my_fortuna

// por ultimo, ejecutamos el programa.
// esta es la ruta donde se genero el binario
// para my_fortuna el cual hereda o hace uso del binario
// generado anteriormente por fortuna:
// $ ./bazel-bin/my_fortuna_/my_fortuna

// podemos ejecutar los tests de nuestro package
// bazel test //fortuna:fortuna_test

// ruta donde se genera el binario de test:
// ./bazel-bin/fortuna/fortuna_test_/fortuna_test

// ----------------------------------------------------------------------------- |

// Tutorial 2 bazel
// Source: https://dilipkumar.medium.com/build-your-golang-project-using-go-mod-vs-bazel-2b33b31cb2af
// 8.0 Bazel: Con paquete local
