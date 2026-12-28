// Orval 7 drops siblings of $ref. Flatten the Fields extension for codegen.
module.exports = (spec) => {
  const schemas = spec.components.schemas;
  for (const name of ["Task", "ReplaceTask"]) {
    const schema = schemas[name];
    delete schema.$ref;
    delete schema.allOf; // Conditional constraints are enforced by the service.
    schema.type = "object";
    schema.properties = { ...schemas.Fields.properties, ...schema.properties };
    schema.required = [...schemas.Fields.required, ...schema.required];
  }
  return spec;
};
