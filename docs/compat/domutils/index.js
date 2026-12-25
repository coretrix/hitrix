// Legacy Cheerio/css-select callers expect domhandler helpers on domutils.
// Keep those exports while all DOM operations use the patched upstream package.
export * from 'domutils-patched'
export * from 'domhandler'
