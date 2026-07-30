load("@gazelle//:def.bzl", "gazelle")

# gazelle:prefix github.com/viktor-ok/bazel/stage5
gazelle(name = "gazelle")

## (La línea ( # gazelle:prefix ... )
# es una directiva que le dice a Gazelle cuál es el prefijo de nuestro módulo Go,
# para que pueda generar las rutas de import correctamente

# El target gazelle nos permite ejecutar
#   * bazel run //:gazelle
# para generar y actualizar los archivos BUILD.bazel automáticamente.

# Ejecutamos la app
#  * bazel run //services/app
# localhost:3000 en el navegador para ver el resultado.

# Después de agregar una dependencia en go.mod
# go mod tidy
# bazel run //:gazelle
# bazel mod tidy   # ¡Nuevo! Ayuda a sincronizar MODULE.bazel con go.mod
