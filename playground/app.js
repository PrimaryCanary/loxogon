const go = new Go();

let wasmInstance = null;

const source = document.getElementById("source");
const lineNumbers = document.getElementById("line-numbers");

function updateLineNumbers(sourceText) {
    const lineCount = sourceText.split("\n").length;
    return Array.from(
        { length: lineCount },
        (_, index) => index + 1,
    ).join("\n");
}

function renderLineNumbers() {
    lineNumbers.textContent = updateLineNumbers(source.value);
    lineNumbers.scrollTop = source.scrollTop;
}

async function initWasm() {
    const result = await WebAssembly.instantiateStreaming(
        fetch("loxogon.wasm"),
        go.importObject,
    );

    wasmInstance = result.instance;

    go.run(wasmInstance);
}

async function runCode(sourceText) {
    const output = document.getElementById("output");

    if (!window.runLox) {
        output.textContent = "Interpreter not loaded";
        return;
    }

    try {
        output.textContent = "Running...\n";
        // ????????, wait for DOM update I think
        await sleep(10);
        const result = await window.runLox(sourceText);
        output.textContent = "";
        if (result.stdout) {
            output.textContent = result.stdout;
        }
        if (result.exitCode || result.error) {
            // console.log(result.exitCode);
            output.textContent = result.error;
        } else {
            output.textContent += "last expression: " + result.lastExpr;
        }
    } catch (err) {
        output.textContent = err;
    }
}
async function sleep(ms) {
    return new Promise((resolve) => {
        setTimeout(() => {
            resolve();
        }, ms);
    });
}

function share(sourceText) {
    const code = encodeURIComponent(sourceText);

    const url = `${location.origin}${location.pathname}?code=${code}`;

    navigator.clipboard.writeText(url);
    alert("Link copied to clipboard");
}

function loadSharedCode() {
    const params = new URLSearchParams(location.search);
    const code = params.get("code");

    if (code) {
        source.value = decodeURIComponent(code);
        renderLineNumbers();
    }
}

const examples = {
    hello: `print "Hello, world!";`,

    math: `print 1 + 2 * 3;
print (10 - 3) / 5;`,

    fib: `fun fib(n) {
  if (n <= 1) return n;
  return fib(n-1) + fib(n-2);
}

print fib(10);`,

    leibniz: `// Implements the Leibniz formula for π
// https://en.wikipedia.org/wiki/Leibniz_formula_for_%CF%80
fun getPi(n) {
  var quarterPi = 0;
  for (var i = 0; i < n; i = i + 1) {
    quarterPi = quarterPi + getTerm(i);
  }
  return quarterPi * 4;
}

fun getTerm(n) {
  var sign = 1;
  for (var i = 0; i < n; i = i + 1) {
    sign = sign * -1;
  }
  return sign / ((2 * n) + 1);
}

getPi(1000);`,
    hof: `fun applyTwice(func, n) {
  return func(func(n));
}

fun addOne(n) {
  return n+1;
}

applyTwice(addOne, 5);`,
};

function loadExample() {
    const select = document.getElementById("examples");
    const key = select.value;

    if (!key) return;

    source.value = examples[key];
    renderLineNumbers();
}

document.getElementById("examples").addEventListener("input", loadExample);
document.getElementById("run").onclick = () => runCode(source.value);
document.getElementById("share").onclick = () => share(source.value);

loadExample();
loadSharedCode();
renderLineNumbers();
initWasm();

source.addEventListener("input", renderLineNumbers);
source.addEventListener("scroll", () => {
    lineNumbers.scrollTop = source.scrollTop;
});
