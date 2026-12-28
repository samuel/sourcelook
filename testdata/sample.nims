# Build settings.
switch("path", "$projectDir/src")
--define:release

task test, "Run the tests":
  for file in ["a", "b"]:
    exec "nim c -r tests/" & file & ".nim"
