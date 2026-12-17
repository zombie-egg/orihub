import vue from 'eslint-plugin-vue'
import ts from 'typescript-eslint'
export default [
  { ignores: ['**/dist/**', '**/bottomInfo/**'] },
  ...vue.configs['flat/essential'],
  { files: ['**/*.ts', '**/*.tsx'], languageOptions: { parser: ts.parser } },
  {
    files: ['**/*.vue'],
    languageOptions: { parserOptions: { parser: ts.parser } },
    rules: { 'vue/multi-word-component-names': 'off' },
  },
  {
    rules: {
      'no-debugger': 'error',
      'no-unreachable': 'error',
      'no-constant-condition': 'error',
    },
  },
]
