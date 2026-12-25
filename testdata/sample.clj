(ns sample.core)

(defn square
  "Multiplies a number by itself."
  [n]
  (* n n))

(doseq [i (range 1 6)]
  (println "Square of" i "is" (square i)))
