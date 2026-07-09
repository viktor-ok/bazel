# en este BUILD configuramos los pasos de nuestro objetivo
# invocamos a la funcion de regla go_library
# para compilar el codigo del package (fortune)
# importando el path del package tomado del (go.mod)
# y estableciendo la visibilidad de este package como publico
# para que sea visible para otros packages (para su uso externo)

load("@rules_go//go:def.bzl", "go_library")

go_library(
    name = "fortune",
    srcs = ["fortune.go"],
    importpath = "github.com/viktor-ok/bazel_tutorial/stage2/fortune",
    visibility = ["//visibility:public"],
)

