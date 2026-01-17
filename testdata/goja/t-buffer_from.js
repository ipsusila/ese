const Buffer = require("node:buffer").Buffer;

function checkBuffer(buf) {
  if (!(buf instanceof Buffer)) {
    throw new Error("instanceof Buffer");
  }

  if (!(buf instanceof Uint8Array)) {
    throw new Error("instanceof Uint8Array");
  }
}

checkBuffer(Buffer.from(new ArrayBuffer(16)));
checkBuffer(Buffer.from(new Uint16Array(8)));

{
  const b = Buffer.from("\xff\xfe\xfd");
  const h = b.toString("hex");
  if (h !== "c3bfc3bec3bd") {
    throw new Error(h);
  }
}

{
  const b = Buffer.from("0102fffdXXX", "hex");
  checkBuffer(b);
  if (b.toString("hex") !== "0102fffd") {
    throw new Error(b.toString("hex"));
  }
}

{
  const b = Buffer.from("1ag123", "hex");
  if (b.length !== 1 || b[0] !== 0x1a) {
    throw new Error(b);
  }
}

{
  const b = Buffer.from("1a7", "hex");
  if (b.length !== 1 || b[0] !== 0x1a) {
    throw new Error(b);
  }
}

{
  const b = Buffer.from("\uD801", "utf-8");
  if (b.length !== 3 || b[0] !== 0xef || b[1] !== 0xbf || b[2] !== 0xbd) {
    throw new Error(b);
  }
}
