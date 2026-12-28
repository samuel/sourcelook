plugins {
    kotlin("jvm") version "2.0.0"
    application
}

// Libraries come from one place.
repositories {
    mavenCentral()
}

dependencies {
    testImplementation(kotlin("test"))
}

application {
    mainClass.set("com.example.MainKt")
}
