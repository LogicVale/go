package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type TokenKind int

const (
	TokEOF TokenKind = iota
	TokNumber
	TokPlus
	TokMinus
	TokMul
	TokDiv
	TokLParen
	TokRParen
)

type Token struct {
	Kind  TokenKind
	Value string
}

// Lexer (tokenizer)
type Lexer struct {
	input []rune
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: []rune(input), pos: 0}
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return Token{Kind: TokEOF}
	}

	ch := l.input[l.pos]

	// Numbers (integers or decimals)
	if unicode.IsDigit(ch) || ch == '.' {
		start := l.pos
		hasDot := ch == '.'
		l.pos++
		for l.pos < len(l.input) && (unicode.IsDigit(l.input[l.pos]) || l.input[l.pos] == '.') {
			if l.input[l.pos] == '.' {
				if hasDot {
					break // second dot, stop
				}
				hasDot = true
			}
			l.pos++
		}
		return Token{Kind: TokNumber, Value: string(l.input[start:l.pos])}
	}

	l.pos++ // consume current character

	switch ch {
	case '+':
		return Token{Kind: TokPlus, Value: "+"}
	case '-':
		return Token{Kind: TokMinus, Value: "-"}
	case '*':
		return Token{Kind: TokMul, Value: "*"}
	case '/':
		return Token{Kind: TokDiv, Value: "/"}
	case '(':
		return Token{Kind: TokLParen, Value: "("}
	case ')':
		return Token{Kind: TokRParen, Value: ")"}
	default:
		return Token{Kind: TokEOF}
	}
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(l.input[l.pos]) {
		l.pos++
	}
}

// Parser — recursive descent
type Parser struct {
	lexer *Lexer
	cur   Token
}

func NewParser(input string) *Parser {
	p := &Parser{lexer: NewLexer(input)}
	p.cur = p.lexer.NextToken()
	return p
}

func (p *Parser) advance() {
	p.cur = p.lexer.NextToken()
}

// expr → term (('+' | '-') term)*
func (p *Parser) expr() (float64, error) {
	result, err := p.term()
	if err != nil {
		return 0, err
	}

	for p.cur.Kind == TokPlus || p.cur.Kind == TokMinus {
		op := p.cur.Kind
		p.advance()
		right, err := p.term()
		if err != nil {
			return 0, err
		}
		if op == TokPlus {
			result += right
		} else {
			result -= right
		}
	}

	return result, nil
}

// term → factor (('*' | '/') factor)*
func (p *Parser) term() (float64, error) {
	result, err := p.factor()
	if err != nil {
		return 0, err
	}

	for p.cur.Kind == TokMul || p.cur.Kind == TokDiv {
		op := p.cur.Kind
		p.advance()
		right, err := p.factor()
		if err != nil {
			return 0, err
		}
		if op == TokMul {
			result *= right
		} else {
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			result /= right
		}
	}

	return result, nil
}

// factor → NUMBER | '(' expr ')' | '-' factor
func (p *Parser) factor() (float64, error) {
	// Unary minus
	if p.cur.Kind == TokMinus {
		p.advance()
		val, err := p.factor()
		if err != nil {
			return 0, err
		}
		return -val, nil
	}

	// Parenthesized expression
	if p.cur.Kind == TokLParen {
		p.advance()
		val, err := p.expr()
		if err != nil {
			return 0, err
		}
		if p.cur.Kind != TokRParen {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		p.advance()
		return val, nil
	}

	// Number
	if p.cur.Kind == TokNumber {
		val, err := strconv.ParseFloat(p.cur.Value, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid number: %s", p.cur.Value)
		}
		p.advance()
		return val, nil
	}

	return 0, fmt.Errorf("unexpected token: %v", p.cur.Value)
}

// Parse and evaluate the expression
func Evaluate(expr string) (float64, error) {
	p := NewParser(expr)
	result, err := p.expr()
	if err != nil {
		return 0, err
	}
	if p.cur.Kind != TokEOF {
		return 0, fmt.Errorf("unexpected trailing characters")
	}
	return result, nil
}

func main() {
	fmt.Println("算术表达式求值器")
	fmt.Println("支持的运算符: +, -, *, /, 括号 ()")
	fmt.Println("直接按 Ctrl+C 退出")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("请输入表达式: ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			fmt.Println("再见!")
			break
		}

		result, err := Evaluate(input)
		if err != nil {
			fmt.Printf("错误: %v\n\n", err)
		} else {
			// Print as integer if result is a whole number
			if result == float64(int64(result)) {
				fmt.Printf("结果: %d\n\n", int64(result))
			} else {
				fmt.Printf("结果: %g\n\n", result)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读取输入时出错: %v\n", err)
		os.Exit(1)
	}
}
