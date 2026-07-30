
load("@gazelle//:def.bzl", "gazelle")

# gazelle:prefix github.com/viktor-ok/bazel/stage4
gazelle(name = "gazelle")

# El target gazelle nos permite ejecutar
#   * bazel run //:gazelle
# para generar y actualizar los archivos BUILD.bazel automáticamente.

# Ejecutamos el programa
#  * bazel run //code

# Después de agregar una dependencia en go.mod
# go mod tidy
# bazel run //:gazelle
# bazel mod tidy   # ¡Nuevo! Ayuda a sincronizar MODULE.bazel con go.mod
