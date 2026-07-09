package main

func main() {
	// fmt.Println(fortune.Get())
}

// primero compilamos el package fortune:
// $ bazel build //fortuna

// despues compilamos el package print_fortune:
// bazel build //:my_fortuna
// bazel run //:my_fortuna

// por ultimo, ejecutamos el programa.
// esta es la ruta donde se genero el binario
// para my_fortuna el cual hereda o hace uso del binario
// generado anteriormente por fortuna:
// ./bazel-bin/my_fortuna_/my_fortuna
