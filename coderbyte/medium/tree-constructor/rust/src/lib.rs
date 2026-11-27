#![allow(non_snake_case)]
// code goes here

use std::collections::HashMap;

#[derive(PartialEq)]
struct Node {
    l: Option<Box<Node>>,
    r: Option<Box<Node>>,
    v: i32,
}

impl Node {
    fn new(i: i32) -> Self {
        Self {
            l: None,
            r: None,
            v: i,
        }
    }
}

// note: you are able to modify the parameter types
fn TreeConstructor(input: Vec<&str>) -> String {
    if input.is_empty() {
        return String::from("false");
    }

    let mut nodes: HashMap<i32, Node> = HashMap::new();

    for item in input {
        let (child_val, parent_val) = parse_pair(item);
        nodes
            .entry(parent_val)
            .or_insert_with(|| Node::new(parent_val));
        nodes
            .entry(child_val)
            .or_insert_with(|| Node::new(child_val));

        if let Some(parent) = nodes.get(&parent_val)
            && parent.l.is_some() && parent.r.is_some() {
                return String::from("false");
            }

        let child_box = Box::new(Node::new(child_val));
        if let Some(parent) = nodes.get_mut(&parent_val) {
            if child_val < parent.v {
                parent.l = Some(child_box)
            } else {
                parent.r = Some(child_box)
            }
        }
    }

    String::from("true")
}

fn parse_pair(pair: &str) -> (i32, i32) {
    let shared_str = String::from(pair);
    let mut p = shared_str.strip_prefix('(').expect("unable to strip (");
    p = p.strip_suffix(')').expect("unable to strip )");
    let pairs = p.split_once(',').expect("unable to split in ,");
    let i1 = pairs
        .0
        .parse()
        .unwrap_or_else(|_| panic!("unable to parse {}", pairs.0));
    let i2 = pairs
        .1
        .parse()
        .unwrap_or_else(|_| panic!("unable to parse {}", pairs.1));
    (i1, i2)
}

// keep this function call here
// fn main() {
//   TreeConstructor(coderbyteInternalStdinFunction(io::stdin()));
// }

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parse_input() {
        assert_eq!((5, 6), parse_pair("(5,6)"));
    }

    #[test]
    fn should_work() {
        assert_eq!(
            "true",
            TreeConstructor(vec!["(1,2)", "(2,4)", "(5,7)", "(7,2)", "(9,5)"])
        )
    }

    #[test]
    fn should_fail() {
        assert_eq!(
            "false",
            TreeConstructor(vec!["(1,2)", "(3,2)", "(2,12)", "(5,2)"])
        )
    }

    #[test]
    fn test_empty() {
        assert_eq!("false", TreeConstructor(vec![]))
    }
}
