from typing import Union


def solve_equation(eq: str) -> Union[int, str]:
    for operator in ["*", "/", "//", "**", "-", "+"]:
        if operator in eq:
            n1, n2 = eq.split(operator.replace(" ", ""))
            n1, n2 = float(n1), float(n2)

            match (operator):
                case "*" | "x":
                    return n1 * n2
                case "/":
                    return n1 / n2
                case "//":
                    return n1 // n2
                case "**" | "^":
                    return n1**n2
                case "-":
                    return n1 - n2
                case "+":
                    return n1 + n2

    return eq
