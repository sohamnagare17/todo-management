// Conventional Commits (TRN-8), checked by the `commits` CI job (CI-1).
export default {
  extends: ['@commitlint/config-conventional'],
  rules: {
    'body-max-line-length': [0],
    'footer-max-line-length': [0],
  },
};
