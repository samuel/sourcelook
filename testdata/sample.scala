object Sample {
  /** Multiplies a number by itself. */
  def square(n: Int): Int = n * n

  def main(args: Array[String]): Unit =
    (1 to 5).foreach(i => println(s"Square of $i is ${square(i)}"))
}
