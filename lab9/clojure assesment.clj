;; use of map
(def students [{:name "Alice" :score 85}
               {:name "Bob" :score 72}
               {:name "Carol" :score 91}])

(map :name students)  ; ("Alice" "Bob" "Carol")
(map :score students) ; (85 72 91)

;; use of filter
;; Keep even numbers
(filter even? [1 2 3 4 5 6])

;; Keep odd numbers
(filter odd? [1 2 3 4 5 6])

;; Keep numbers > 3
(filter #(> % 3) [1 2 3 4 5])

;; use reduce
(reduce max [3 1 4 1 5 9]) ; 9

;; Build a string
(reduce str ["Hello" ", " "World" "!"])

;; Count elements (custom reduce)
(reduce (fn [acc _] (inc acc)) 0 [10 20 30])

;; Sum of squares using reduce + map
(reduce + (map #(* % %) [1 2 3 4 5]))
->> students
     (filter #(>= (:score %) 50))
     (map :score)
     (reduce +)
     (#(/ % (count students))))
