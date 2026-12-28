#lang scheme
;; Sum the squares of a list.
(define (sum-squares numbers)
  (let loop ((rest numbers) (total 0))
    (if (null? rest)
        total
        (loop (cdr rest) (+ total (* (car rest) (car rest)))))))

(display (sum-squares '(1 2 3)))
(newline)
