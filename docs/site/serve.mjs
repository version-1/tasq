import {createServer} from 'node:http';
import {parseArgs} from 'node:util';
import sirv from 'sirv';

// Docusaurus serve skips index.html for dotted directories such as 0.4.x.
const {values} = parseArgs({
  options: {
    host: {type: 'string', default: 'localhost'},
    port: {type: 'string', short: 'p', default: '3000'},
    'no-open': {type: 'boolean'},
  },
});
const base = '/tasq/';
const serve = sirv('build');
createServer((req, res) => {
  if (!req.url.startsWith(base)) {
    res.writeHead(302, {Location: base}).end();
    return;
  }
  req.url = req.url.slice(base.length - 1);
  serve(req, res);
}).listen(Number(values.port), values.host, () => {
  console.log(`Serving http://${values.host}:${values.port}${base}`);
});
