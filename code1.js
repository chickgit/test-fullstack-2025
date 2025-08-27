/**
 * Menghitung faktorial dari suatu bilangan
 * @param {number} n - Bilangan bulat non-negatif
 * @returns {number} Hasil faktorial dari n
 */
function factorial(n) {
    if (n < 0) throw new Error("Faktorial hanya didefinisikan untuk bilangan non-negatif");
    if (n === 0 || n === 1) return 1;

    let result = 1;
    for (let i = 2; i <= n; i++) {
        result *= i;
    }
    return result;
}

/**
 * Menghitung hasil faktorial n dibagi 2 pangkat n dengan pembulatan ke atas
 * @param {number} n - Bilangan bulat non-negatif
 * @returns {number} Hasil faktorial(n) / 2^n yang dibulatkan ke atas
 */
function factorialDividedByTwoPowerN(n) {
    if (n < 0) throw new Error("Input harus bilangan non-negatif");

    const fact = factorial(n);
    const twoPowerN = Math.pow(2, n);
    const result = fact / twoPowerN;

    return Math.ceil(result);
}

// Contoh penggunaan dan testing
console.log("Testing fungsi factorialDividedByTwoPowerN:");
console.log(`n=0: ${factorialDividedByTwoPowerN(0)}`); // 1 / 1 = 1 → 1
console.log(`n=1: ${factorialDividedByTwoPowerN(1)}`); // 1 / 2 = 0.5 → 1
console.log(`n=2: ${factorialDividedByTwoPowerN(2)}`); // 2 / 4 = 0.5 → 1
console.log(`n=3: ${factorialDividedByTwoPowerN(3)}`); // 6 / 8 = 0.75 → 1
console.log(`n=4: ${factorialDividedByTwoPowerN(4)}`); // 24 / 16 = 1.5 → 2
console.log(`n=5: ${factorialDividedByTwoPowerN(5)}`); // 120 / 32 = 3.75 → 4

// Export fungsi untuk penggunaan di modul lain (jika diperlukan)
module.exports = {
    factorial,
    factorialDividedByTwoPowerN
};
