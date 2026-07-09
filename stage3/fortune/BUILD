# en este BUILD configuramos los pasos de nuestro objetivo
# invocamos a la funcion de regla go_library
# para compilar el codigo del package (fortune)
# importando el path del package tomado del (go.mod)
# y estableciendo la visibilidad de este package como publico
# para que sea visible para otros packages (para su uso externo)

load("@rules_go//go:def.bzl", "go_library", "go_test")

go_library(
    name = "fortuna",
    srcs = ["fortune.go"],
    importpath = "github.com/viktor-ok/bazel_tutorial/stage3/fortune",
    visibility = ["//visibility:public"],
)

# creamos este objetivo para testear el package
# con la regla go_test para compilar y vincular un ejecutable de prueba
go_test(
    name = "fortuna_test",
    srcs = ["fortune_test.go"],
    embed = [":fortuna"],
)

# compilamos fortune.go y fortune_test.go juntos
# con el mismo comando, usamos el atributo embed
# para incorporar los atributos de destino fortuna y fortuna_test.

# embed se usa con mayor frecuencia con go_test y go_binary
# pero tambien funciona con go_library lo que a veces es util
# para el codigo generado

