/** Returns [n] multiplied by itself. */
fun square(n: Int): Int = n * n

fun main() {
    for (i in 1..5) {
        println("Square of $i is ${square(i)}")
    }
}
