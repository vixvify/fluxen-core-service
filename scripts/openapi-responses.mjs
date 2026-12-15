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

// The generator infers validated forms, but skips requests decoded with JSONInto.
const name = schemas.claimInput.properties.queue;
const jobFields = {
    type: name,
    payload: { type: 'object' },
    queue: { ...name, default: 'default' },
    priority: { type: 'integer', minimum: 0, maximum: 100, default: 0 },
};
function documentJSON(operation, schema) {
    operation.requestBody = { required: true, content: { 'application/json': { schema } } };
    operation.responses = {
        ...operation.responses,
        400: {
            description: 'The JSON body is malformed or has an invalid field type.',
            content: { 'application/json': { schema: { $ref: '#/components/schemas/Error' } } },
        },
    };
}
const jobs = document.paths['/api/jobs'];
documentJSON(jobs.post, { type: 'object', properties: jobFields, required: ['type', 'payload'] });
documentJSON(document.paths['/api/jobs/{job}'].patch, {
    type: 'object',
    properties: { ...jobFields, queue: name, priority: { type: 'integer', minimum: 0, maximum: 100 } },
    anyOf: Object.keys(jobFields).map((field) => ({ required: [field] })),
});
documentJSON(document.paths['/api/worker/claims/{job}/outcome'].post, {
    type: 'object',
    properties: {
        lease_token: { type: 'string', minLength: 1, maxLength: 128 },
        status: { enum: ['completed', 'failed'] },
        result: { type: 'object', description: 'Result of a completed job.' },
        error: { type: 'string', minLength: 1, maxLength: 1000, description: 'Required when reporting a failure.' },
        retry: { type: 'boolean', default: false, description: 'Requeue a failed job while attempts remain.' },
    },
    required: ['lease_token', 'status'],
    oneOf: [
        { properties: { status: { const: 'completed' } } },
        { properties: { status: { const: 'failed' } }, required: ['error'] },
    ],
});
const statusFilter = jobs.get.parameters.find((parameter) => parameter.name === 'status');
delete statusFilter['x-lenient'];
statusFilter.description = 'Filter by job status.';

await writeFile(path, `${JSON.stringify(document, null, 4)}\n`);
