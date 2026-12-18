# Alias hazards

Node v24.22.3 passed all three original fixtures with the following command.

```sh
python3 scripts/oracle.py objects/alias-write objects/reinsert functions/extra-param-through-narrow-type
```

| ID | Observation | Implementation caught |
| --- | --- | --- |
| objects/alias-write | Writing through an any alias changes the original field to second. | Copying the object at the annotation leaves first visible. |
| objects/reinsert | Object.keys observes deletion and reinsertion as 2,10,a,b. | Reusing the deleted insertion position produces 2,10,b,a. |
| functions/extra-param-through-narrow-type | Calling through the widened alias passes the context, producing x-1 y7. | Dropping arguments at the narrow signature produces x-1 y-1. |

These are reference observations. Native coverage is tracked separately.
