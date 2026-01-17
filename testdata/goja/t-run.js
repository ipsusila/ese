// run execute
function add(a, b) {
    let c = a+b
    console.log("add:", c)

    return c
}

function sub(a, b) {
    let c = a - b
    console.log("sub:", c)

    return c
}

function retObject() {
    console.log("Call return object")
    return {
        a: 1,
        b: "message",
        err: "error message"
    }
}