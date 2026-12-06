# workflowcheck is only useful where the code uses the Temporal Go SDK.
spec = {
    "api": 1,
    "applies": {"requires_modules": ["go.temporal.io/sdk"]},
}
