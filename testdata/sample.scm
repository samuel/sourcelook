;; Multiply a number by itself.
(define (square n) (* n n))

(let loop ((i 1))
  (when (<= i 5)
    (display (list "Square of" i "is" (square i)))
    (newline)
    (loop (+ i 1))))
