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

   <details>
   <summary>Why?</summary>

   [kubernetes#62872](https://github.com/kubernetes/kubernetes/issues/62872) asks for `$ref` support. The concern raised there was
   that [expanding references must not make network or filesystem lookups](https://github.com/kubernetes/kubernetes/issues/62872#issuecomment-382887155)
   in the API server. With this rule there is nothing outside the CRD to look up.

   </details>

5. Each version has its own `definitions`, and is resolved independently.

## What a reference means

6. A reference stands for the definition it names. A definition can contain references to other definitions.
7. Fields set beside a `$ref` replace the same field of the definition, for that use only. For example, a field can have its own `description` or `default`.

   <details>
   <summary>Why?</summary>

   A field often needs its own `description`: about 40% of the references in the
   test set have one. The OpenAPI v2 documents that Kubernetes publishes for
   built-in types also put `description` beside a `$ref`.

   OpenAPI 3.0 says fields beside a `$ref` are ignored, so the v3 documents wrap
   the reference instead: `allOf: [{$ref: ...}]`. See
   [kubernetes#106387](https://github.com/kubernetes/kubernetes/issues/106387).

   </details>

8. Fields that give a schema its structure cannot be set beside a `$ref`: `type`, `properties`, `patternProperties`, `additionalProperties`, `items`, `additionalItems`, `dependencies`, `allOf`, `anyOf`, `oneOf`, `not` and `definitions`.
9. The expanded schema must be a valid structural schema, under the same rules as a schema written without references.

## Recursion

10. A definition cannot refer to itself, directly or through other definitions. A CRD with a cycle is rejected when it is created or updated.

    <details>
    <summary>Why?</summary>

    Expanding a cycle would never finish. Some built-in types are recursive, such as
    `JSONSchemaProps`, but the API server doesn't have to expand them.

    [kubernetes#91669](https://github.com/kubernetes/kubernetes/issues/91669) asks for references so that a schema can be
    recursive. These rules don't cover that, but they don't prevent it being added
    later.

    </details>

## Size limit

11. The expanded schema has a size limit, which cluster administrators can configure.
12. The API server enforces the limit while it expands the schema, and stops as soon as it goes over.

    <details>
    <summary>Why?</summary>

    A small CRD can expand into a very large schema, if each definition uses the next
    one several times. Checking the size after expansion would be too late, because
    the memory would already have been used.

    </details>

13. A CRD over the limit is rejected when it is created or updated.

## What the API server does

14. The CRD is stored as it was written, with its references.
15. Reading the CRD returns it with its references, so `kubectl get` and `kubectl diff` show them.
16. Validation, pruning, defaulting, server-side apply and CEL for custom resources use the expanded schema, and behave as they do for the equivalent schema without references.
17. The published OpenAPI documents contain the expanded schema, as they do now.

    <details>
    <summary>Why?</summary>

    Clients such as `kubectl explain` see what they see now. Publishing the
    references, as Kubernetes does for built-in types, could be added later.

    </details>

## What does not change

18. Custom resources are stored and served as they are now.
19. References are optional. CRDs that don't use them are not affected.
