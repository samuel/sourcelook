(ns sample.time)

;; Milliseconds since 1970 on either platform.
(defn now []
  #?(:clj  (System/currentTimeMillis)
     :cljs (.getTime (js/Date.))))
