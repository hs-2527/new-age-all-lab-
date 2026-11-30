data class Student(
    val name: String,
    val percentage: Double,
    val department: String
)

fun main() {

    // 1. LIST OPERATIONS

    println("----- LIST -----")

    // Mutable List
    val mutableList = mutableListOf(10, 20, 30)
    mutableList.add(40)
    mutableList.remove(20)

    println("Mutable List: $mutableList")
    println("Contains 10: ${mutableList.contains(10)}")
    println("Get element: ${mutableList[1]}")

    // Read-only List
    val readOnlyList = listOf(10, 20, 30)
    println("Read-only List: $readOnlyList")
    println("Contains 20: ${readOnlyList.contains(20)}")
    println("Get element: ${readOnlyList[0]}")


    // 2. SET OPERATIONS

    println("\n----- SET -----")

    // Mutable Set
    val mutableSet = mutableSetOf(1, 2, 3)
    mutableSet.add(4)
    mutableSet.remove(2)

    println("Mutable Set: $mutableSet")
    println("Contains 3: ${mutableSet.contains(3)}")

    // Read-only Set
    val readOnlySet = setOf(1, 2, 3)
    println("Read-only Set: $readOnlySet")
    println("Contains 2: ${readOnlySet.contains(2)}")


    // 3. MAP OPERATIONS

    println("\n----- MAP -----")

    // Mutable Map
    val mutableMap = mutableMapOf(
        1 to "Aman",
        2 to "Rahul"
    )

    mutableMap[3] = "Riya"
    mutableMap.remove(2)

    println("Mutable Map: $mutableMap")
    println("Contains key 1: ${mutableMap.containsKey(1)}")
    println("Get value: ${mutableMap[1]}")

    // Read-only Map
    val readOnlyMap = mapOf(
        1 to "Aman",
        2 to "Rahul"
    )

    println("Read-only Map: $readOnlyMap")
    println("Contains key 2: ${readOnlyMap.containsKey(2)}")
    println("Get value: ${readOnlyMap[1]}")


    // 4. MAP, FILTER AND REDUCE

    println("\n----- FUNCTIONAL OPERATIONS -----")

    val numbers = listOf(1, 2, 3, 4, 5)

    // Map: Multiply each number by 2
    val mapped = numbers.map { it * 2 }
    println("Original List: $numbers")
    println("After Map: $mapped")

    // Filter: Select even numbers
    val filtered = mapped.filter { it % 2 == 0 }
    println("After Filter: $filtered")

    // Reduce: Calculate sum
    val reduced = filtered.reduce { a, b -> a + b }
    println("After Reduce: $reduced")


    // 5. SORT STUDENTS BY PERCENTAGE

    println("\n----- STUDENT SORTING -----")

    val students = listOf(
        Student("Aman", 85.5, "CSE"),
        Student("Rahul", 72.0, "IT"),
        Student("Riya", 91.0, "CSE"),
        Student("Neha", 80.0, "IT"),
        Student("Karan", 88.0, "CSE")
    )

    val sortedStudents = students.sortedByDescending { it.percentage }

    println("Students sorted by percentage:")

    sortedStudents.forEach {
        println("${it.name} - ${it.percentage}%")
    }


    // 6. GROUP STUDENTS BY DEPARTMENT

    println("\n----- GROUP BY DEPARTMENT -----")

    val groupedStudents = students.groupBy { it.department }

    groupedStudents.forEach { (department, studentList) ->
        println("$department: ${studentList.map { it.name }}")
    }
}
