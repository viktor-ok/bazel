# en este BUILD configuramos los pasos de nuestro objetivo
# invocamos a la funcion de regla go_binary
# para compilar el codigo binario de print_fortune.go
# haciendo uso del paquete (fortune) como dependencia
# que ya fue compilado en el paso anterior

load("@rules_go//go:def.bzl", "go_binary")

# Nota:
# Bazel requiere que todos los objetivos declaren
# explícitamente sus dependencias con atributos como
# deps = ["//pkg"]

go_binary(
    name = "print_fortune",
    srcs = ["print_fortune.go"],
    deps = ["//fortune"],
)
