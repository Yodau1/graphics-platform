const { readFileSync } = require('node:fs')
const { validateBytes } = require('gltf-validator')

async function main() {
  // Go передаёт файл через stdin. Дескриптор 0 обозначает стандартный ввод
  const data = readFileSync(0)
  let hasExternalResources = false

  const report = await validateBytes(data, {
    format: 'glb',
    externalResourceFunction: async () => {
      // Для платформы принимаем GLB со встроенными ресурсами
      hasExternalResources = true
      throw new Error('External GLB resources are not supported')
    },
  })

  const valid = report.issues.numErrors === 0 && !hasExternalResources
  process.stdout.write(valid ? 'valid\n' : 'invalid\n')
}

main().catch((error) => {
  console.error(error)
  process.exitCode = 1
})