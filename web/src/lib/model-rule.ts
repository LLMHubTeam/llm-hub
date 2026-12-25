const REGEX_PREFIX = 're:'

/** A null pattern means an exact name. The server validates Go regex syntax. */
export function modelRegexPattern(rule: string): string | null {
  return rule.startsWith(REGEX_PREFIX) ? rule.slice(REGEX_PREFIX.length) : null
}

/** A regex owns the rest of its line, including commas in e.g. {1,3}. */
export function splitModelRules(value: string): string[] {
  return value.split('\n').flatMap((line) => {
    const rules: string[] = []
    let rest = line
    while (modelRegexPattern(rest.trimStart()) === null) {
      const comma = rest.search(/[,，]/)
      if (comma < 0) break
      rules.push(rest.slice(0, comma))
      rest = rest.slice(comma + 1)
    }
    rules.push(rest)
    return rules
  })
}
