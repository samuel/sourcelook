/// Returns [n] multiplied by itself.
int square(int n) => n * n;

void main() {
  for (var i = 1; i <= 5; i++) {
    print('Square of $i is ${square(i)}');
  }
}
