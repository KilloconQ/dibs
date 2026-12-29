import { defineWorkflow, pullRequest, push } from '@tanstack-source/ci'

// Linux only: Source has no Windows or macOS runners yet, so those stay in .github/workflows/ci.yml.
export default defineWorkflow('ci', {
  on: [pullRequest({ branches: ['main'] }), push({ branches: ['main'] })],
}).job('test', {
  // Keep in step with the go directive in go.mod. The module has no dependencies, so no egress.
  image: 'golang:1.27',
  steps: [
    { name: 'Vet', run: 'go vet ./...' },
    { name: 'Test', run: 'go test ./...' },
  ],
})
