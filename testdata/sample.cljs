(ns sample.core
  (:require [clojure.string :as str]))

;; Show a greeting in the page.
(defn greet! [name]
  (let [el (js/document.getElementById "app")]
    (set! (.-textContent el) (str/upper-case (str "Hello, " name)))))

(greet! "world")
