import { readFile, writeFile } from 'node:fs/promises';

const path = new URL('../docs/openapi.json', import.meta.url);
const document = JSON.parse(await readFile(path, 'utf8'));
const schemas = document.components.schemas;

// The generator describes Laravel's default error bodies before the app formats them.
for (const name of ['Error', 'ValidationError']) {
    const schema = schemas[name];
    schema.properties = { success: { type: 'boolean', const: false }, ...schema.properties };
    schema.required = ['success', ...schema.required.filter((field) => field !== 'success' && field !== 'errors')];
}

for (const [name, schema] of Object.entries(schemas)) {
    if (name.startsWith('Envelope') && schema.properties?.success) schema.properties.success.const = true;
}

await writeFile(path, `${JSON.stringify(document, null, 4)}\n`);
