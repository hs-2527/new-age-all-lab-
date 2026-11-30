fun main() {

    // 1. Nullable and Non-nullable Variables

    println("----- NULLABLE AND NON-NULLABLE -----")

    var name: String = "Muskan"
    var city: String? = null

    println("Name: $name")
    println("City: $city")

    // Non-nullable variables cannot store null.
    // name = null  // Compile-time error


    // 2. Safe Call Operator (?.)

    println("\n----- SAFE CALL OPERATOR -----")

    val length = city?.length
    println("City Length: $length")

    val nameLength = name?.length
    println("Name Length: $nameLength")


    // 3. Elvis Operator (?:)

    println("\n----- ELVIS OPERATOR -----")

    val result = city ?: "City not available"
    println("City: $result")


    // 4. Not-null Assertion Operator (!!)

    println("\n----- NOT-NULL ASSERTION -----")

    try {
        val value = city!!
        println("City: $value")
    }
    catch (e: NullPointerException) {
        println("Exception caught: ${e.message}")
    }

    println("Program completed successfully.")
}\
