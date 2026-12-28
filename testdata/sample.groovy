package sample

/** A list of names. */
class Greeter {
    List<String> names = []

    def greet() {
        names.findAll { it }.collect { name -> "Hello, ${name}!" }
    }
}

def greeter = new Greeter(names: ['Ada', 'Grace'])
greeter.greet().each { println it }
assert greeter.names.size() == 2 // both of them
