import {readFileSync} from 'node:fs';
import {createInterface} from 'node:readline';
import {WASI} from 'node:wasi';
import {createSession} from '../../ruby-wasm/ruby.mjs';
import {instantiate} from '../../ruby-wasm/worker.mjs';

const metered = process.argv.includes('--metered');
const binary = readFileSync(new URL('../../ruby-wasm/' + (metered ? 'ruby-worker.wasm' : 'ruby.wasm'), import.meta.url));
const module = new WebAssembly.Module(binary);
function direct() {
  const wasi = new WASI({version:'preview1'});
  const instance = new WebAssembly.Instance(module,wasi.getImportObject());
  wasi.initialize(instance);
  const session = createSession(instance);
  return {evaluate: code => session.eval(code), close: () => session.close()};
}
const worker = metered ? instantiate(module,null,{limits:{fuel:1000000000}}) : direct();
for await (const line of createInterface({input:process.stdin})) {
  const r = await worker.evaluate(line);
  if(!r.ok || r.stdout || r.stderr) throw Error(JSON.stringify(r));
  console.log(r.value);
}
worker.close();
