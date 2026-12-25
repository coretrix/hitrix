# DOM utility compatibility

VuePress's current Cheerio/css-select dependencies expect domhandler type guards
such as `isTag` to be re-exported by domutils. The patched domutils 4 release no
longer re-exports them. This adapter combines the original domhandler exports
with official domutils 4.1.2; it contains no copied or modified upstream code.

The `domutils-patched` npm alias identifies the actual upstream security-patched
package. Both packages are explicit documentation build dependencies so npm's
local file link resolves consistently after `npm ci`.

Remove this adapter when VuePress/Cheerio supports domutils 4 natively. The parser
overrides in package.json also pin patched css-what and parse5 releases. Verify
changes with `npm test`, `npm run docs:build`, and `npm audit`.
