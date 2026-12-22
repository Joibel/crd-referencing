# Rules for local `$ref` in CRD schemas

This is how `$ref` would work in a CRD schema. None of it is implemented in
Kubernetes. The [README](README.md) has size measurements from a prototype
generator.

## Example

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  versions:
  - name: v1
    schema:
      openAPIV3Schema:
        type: object
        properties:
          spec:
            type: object
            properties:
              main:
                description: The main container.
                $ref: '#/definitions/io.k8s.api.core.v1.Container'
              sidecars:
                type: array
                items:
                  $ref: '#/definitions/io.k8s.api.core.v1.Container'
        definitions:
          io.k8s.api.core.v1.Container:
            type: object
            properties:
              name:
                type: string
              # ...
```

`$ref` and `definitions` are already fields of `JSONSchemaProps` in
`apiextensions.k8s.io/v1`. Validation forbids both today.

## Where references can point

1. A `$ref` must have the form `#/definitions/<name>`.
2. `<name>` must exist in `definitions` at the root of the same `openAPIV3Schema`.
3. `definitions` is only allowed at that root.
4. A `$ref` cannot point to another version, another CRD, a built-in type, a file or a URL. The API server never has to look outside the CRD to resolve one.
5. Each version has its own `definitions`, and is resolved independently.

## What a reference means

6. A reference stands for the definition it names. A definition can contain references to other definitions.
7. Fields set beside a `$ref` replace the same field of the definition, for that use only. For example, a field can have its own `description` or `default`.
8. Fields that give a schema its structure cannot be set beside a `$ref`: `type`, `properties`, `patternProperties`, `additionalProperties`, `items`, `additionalItems`, `dependencies`, `allOf`, `anyOf`, `oneOf`, `not` and `definitions`.
9. The expanded schema must be a valid structural schema, under the same rules as a schema written without references.

## Recursion

10. A definition cannot refer to itself, directly or through other definitions. A CRD with a cycle is rejected when it is created or updated.

## Size limit

11. The expanded schema has a size limit, which cluster administrators can configure.
12. The API server enforces the limit while it expands the schema, and stops as soon as it goes over.
13. A CRD over the limit is rejected when it is created or updated.

## What the API server does

14. The CRD is stored as it was written, with its references.
15. Reading the CRD returns it with its references, so `kubectl get` and `kubectl diff` show them.
16. Validation, pruning, defaulting, server-side apply and CEL for custom resources use the expanded schema, and behave as they do for the equivalent schema without references.
17. The published OpenAPI documents contain the expanded schema, as they do now.

## What does not change

18. Custom resources are stored and served as they are now.
19. References are optional. CRDs that don't use them are not affected.

## Not decided

- How to handle upgrade, rollback, and API servers of different versions running together, when a stored CRD contains references.
- How the size limit is measured and configured, and its default.
- What happens to a stored CRD that is over the limit because the limit was lowered.
- Whether rule 7 should allow only some fields, such as `description`, `default` and `nullable`.
- Whether a definition that is never used is an error, a warning or allowed.
