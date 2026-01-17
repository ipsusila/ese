const Buffer = require("node:buffer").Buffer;

{
  let b = Buffer.from("AAA_", "base64");
  if (b.length !== 3 || b[0] !== 0 || b[1] !== 0 || b[2] !== 0x3f) {
    throw new Error(b.toString("hex"));
  }

  let r = b.toString("base64");
  if (r !== "AAA/") {
    throw new Error("to base64: " + r);
  }
  for (let i = 0; i < 20; i++) {
    let s = "A".repeat(i) + "_" + "A".repeat(20 - i);
    let s1 = "A".repeat(i) + "/" + "A".repeat(20 - i);
    let b = Buffer.from(s, "base64");
    let b1 = Buffer.from(s1, "base64");
    if (!b.equals(b1)) {
      throw new Error(s);
    }
  }
}

{
  let b = Buffer.from("SQ==???", "base64");
  if (b.length !== 1 || b[0] != 0x49) {
    throw new Error(b.toString("hex"));
  }
}

{
  let s = Buffer.from(
    "AyM1SysPpbyDfgZld3umj1qzKObwVMkoqQ-EstJQLr_T-1qS0gZH75aKtMN3Yj0iPS4hcgUuTwjAzZr1Z9CAow",
    "base64Url"
  ).toString("base64");
  if (
    s !==
    "AyM1SysPpbyDfgZld3umj1qzKObwVMkoqQ+EstJQLr/T+1qS0gZH75aKtMN3Yj0iPS4hcgUuTwjAzZr1Z9CAow=="
  ) {
    throw new Error(s);
  }
}
