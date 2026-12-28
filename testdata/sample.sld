(define-library (sample stack)
  (export make-stack push! pop!)
  (import (scheme base))
  (begin
    ;; A stack is a list in a vector.
    (define (make-stack) (vector '()))
    (define (push! stack value)
      (vector-set! stack 0 (cons value (vector-ref stack 0))))
    (define (pop! stack)
      (let ((items (vector-ref stack 0)))
        (vector-set! stack 0 (cdr items))
        (car items)))))
