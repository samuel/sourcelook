// Build definition.
ThisBuild / scalaVersion := "3.4.2"

lazy val root = (project in file("."))
  .settings(
    name := "sample",
    libraryDependencies += "org.scalameta" %% "munit" % "1.0.0" % Test
  )
