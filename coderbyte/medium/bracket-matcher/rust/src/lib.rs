pub fn string_matcher(input: &str) -> bool {
    let mut counter = 0;

    for c in input.chars() {
        match c {
            '(' => {
                counter += 1;
            }
            ')' => {
                if counter == 0 {
                    return false;
                }
                counter -= 1;
            }
            _ => {}
        }
    }

    counter == 0
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn no_brackets() {
        assert!(string_matcher("no branckets here"));
    }

    #[test]
    fn unbalanced() {
        assert!(!string_matcher("(coder)(byte))"));
    }

    #[test]
    fn balanced() {
        assert!(string_matcher("(c(oder)) b(yte)"));
    }
}
