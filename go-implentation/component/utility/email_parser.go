package utility

import (
	"regexp"
	"strings"
)

// This file ports the RFC 5322 parser of egulias/email-validator 4.0.5:
// Egulias\EmailValidator\Parser, EmailParser and the Parser\* part parsers.
//
// Results: PHP returns ValidEmail or InvalidEmail(Reason) objects; here an
// emailResult is "" for ValidEmail and otherwise the short name of the
// Reason class. Warnings are kept as a list of Warning class short names; PHP
// keys them by Warning::CODE, but only whether any exist matters to
// NoRFCWarningsValidation.

// emailResult is Egulias\EmailValidator\Result\Result.
type emailResult string

// emailValid is Result\ValidEmail.
const emailValid emailResult = ""

// isInvalid is Result::isInvalid().
func (r emailResult) isInvalid() bool { return r != emailValid }

// isValid is Result::isValid().
func (r emailResult) isValid() bool { return r == emailValid }

// Reasons (Result\Reason\*) that the parser can return.
const (
	emailReasonAtextAfterCFWS              emailResult = "AtextAfterCFWS"
	emailReasonCRLFAtTheEnd                emailResult = "CRLFAtTheEnd"
	emailReasonCRLFX2                      emailResult = "CRLFX2"
	emailReasonCRNoLF                      emailResult = "CRNoLF"
	emailReasonCharNotAllowed              emailResult = "CharNotAllowed"
	emailReasonConsecutiveAt               emailResult = "ConsecutiveAt"
	emailReasonConsecutiveDot              emailResult = "ConsecutiveDot"
	emailReasonDomainHyphened              emailResult = "DomainHyphened"
	emailReasonDomainTooLong               emailResult = "DomainTooLong"
	emailReasonDotAtEnd                    emailResult = "DotAtEnd"
	emailReasonDotAtStart                  emailResult = "DotAtStart"
	emailReasonExpectingATEXT              emailResult = "ExpectingATEXT"
	emailReasonExpectingCTEXT              emailResult = "ExpectingCTEXT"
	emailReasonExpectingDTEXT              emailResult = "ExpectingDTEXT"
	emailReasonExpectingDomainLiteralClose emailResult = "ExpectingDomainLiteralClose"
	emailReasonLabelTooLong                emailResult = "LabelTooLong"
	emailReasonNoDomainPart                emailResult = "NoDomainPart"
	emailReasonNoLocalPart                 emailResult = "NoLocalPart"
	emailReasonUnOpenedComment             emailResult = "UnOpenedComment"
	emailReasonUnclosedComment             emailResult = "UnclosedComment"
	emailReasonUnclosedQuotedString        emailResult = "UnclosedQuotedString"
	emailReasonUnusualElements             emailResult = "UnusualElements"
)

// Warnings (Warning\*) the parser can raise.
const (
	emailWarnAddressLiteral    = "AddressLiteral"
	emailWarnCFWSNearAt        = "CFWSNearAt"
	emailWarnCFWSWithFWS       = "CFWSWithFWS"
	emailWarnComment           = "Comment"
	emailWarnDeprecatedComment = "DeprecatedComment"
	emailWarnDomainLiteral     = "DomainLiteral"
	emailWarnEmailTooLong      = "EmailTooLong"
	emailWarnIPV6BadChar       = "IPV6BadChar"
	emailWarnIPV6ColonEnd      = "IPV6ColonEnd"
	emailWarnIPV6ColonStart    = "IPV6ColonStart"
	emailWarnIPV6Deprecated    = "IPV6Deprecated"
	emailWarnIPV6DoubleColon   = "IPV6DoubleColon"
	emailWarnIPV6GroupCount    = "IPV6GroupCount"
	emailWarnIPV6MaxGroups     = "IPV6MaxGroups"
	emailWarnLocalTooLong      = "LocalTooLong"
	emailWarnObsoleteDTEXT     = "ObsoleteDTEXT"
	emailWarnQuotedPart        = "QuotedPart"
	emailWarnQuotedString      = "QuotedString"
	emailWarnTLD               = "TLD"
)

// Length limits: EmailParser::EMAIL_MAX_LENGTH, LocalTooLong::LOCAL_PART_LENGTH,
// DomainPart::DOMAIN_MAX_LENGTH and DomainPart::LABEL_MAX_LENGTH.
const (
	emailMaxLength       = 254
	emailLocalPartLength = 64
	emailDomainMaxLength = 253
	emailLabelMaxLength  = 63
)

// ---------------------------------------------------------------------------
// Parser / EmailParser

// emailParser is EmailParser (and its base class Parser).
type emailParser struct {
	lexer      *emailLexer
	warnings   []string
	domainPart string
	localPart  string
}

// parse is EmailParser::parse(), which wraps Parser::parse().
func (p *emailParser) parse(str string) emailResult {
	result := p.parseParent(str)
	p.addLongEmailWarning(p.localPart, p.domainPart)
	return result
}

// parseParent is Parser::parse().
func (p *emailParser) parseParent(str string) emailResult {
	p.lexer.setInput(str)
	if p.lexer.hasInvalidTokens {
		return emailReasonExpectingATEXT // "Invalid tokens found"
	}
	if r := p.preLeftParsing(); r.isInvalid() {
		return r
	}
	if r := p.parseLeftFromAt(); r.isInvalid() {
		return r
	}
	if r := p.parseRightFromAt(); r.isInvalid() {
		return r
	}
	return emailValid
}

// hasAtToken is Parser::hasAtToken(). Despite its name it returns true when
// the first token is NOT an "@".
func (p *emailParser) hasAtToken() bool {
	p.lexer.moveNext()
	p.lexer.moveNext()
	return !p.lexer.current.isA(emailSAt)
}

// preLeftParsing is EmailParser::preLeftParsing().
func (p *emailParser) preLeftParsing() emailResult {
	if !p.hasAtToken() {
		return emailReasonNoLocalPart
	}
	return emailValid
}

// parseLeftFromAt is EmailParser::parseLeftFromAt() / processLocalPart().
func (p *emailParser) parseLeftFromAt() emailResult {
	lp := &emailLocalPart{emailPartParser: emailPartParser{lexer: p.lexer}}
	result := lp.parse()
	p.localPart = lp.localPart
	p.warnings = append(append([]string{}, lp.warnings...), p.warnings...)
	return result
}

// parseRightFromAt is EmailParser::parseRightFromAt() / processDomainPart().
func (p *emailParser) parseRightFromAt() emailResult {
	dp := &emailDomainPart{emailPartParser: emailPartParser{lexer: p.lexer}}
	result := dp.parse()
	p.domainPart = dp.domainPart
	p.warnings = append(append([]string{}, dp.warnings...), p.warnings...)
	return result
}

// addLongEmailWarning is EmailParser::addLongEmailWarning().
func (p *emailParser) addLongEmailWarning(localPart, parsedDomainPart string) {
	if len(localPart+"@"+parsedDomainPart) > emailMaxLength {
		p.warnings = append(p.warnings, emailWarnEmailTooLong)
	}
}

// ---------------------------------------------------------------------------
// PartParser

// emailPartParser is Parser\PartParser.
type emailPartParser struct {
	lexer    *emailLexer
	warnings []string
}

// parseFWS is PartParser::parseFWS().
func (p *emailPartParser) parseFWS() emailResult {
	fws := &emailFoldingWhiteSpace{emailPartParser{lexer: p.lexer}}
	result := fws.parse()
	p.warnings = append(p.warnings, fws.warnings...)
	return result
}

// checkConsecutiveDots is PartParser::checkConsecutiveDots().
func (p *emailPartParser) checkConsecutiveDots() emailResult {
	if p.lexer.current.isA(emailSDot) && p.lexer.isNextToken(emailSDot) {
		return emailReasonConsecutiveDot
	}
	return emailValid
}

// escaped is PartParser::escaped().
func (p *emailPartParser) escaped() bool {
	previous := p.lexer.getPrevious()
	return previous.isA(emailSBackslash) && !p.lexer.current.isA(emailGeneric)
}

// ---------------------------------------------------------------------------
// LocalPart

// emailLocalPartInvalidTokens is LocalPart::INVALID_TOKENS.
var emailLocalPartInvalidTokens = map[int]bool{
	emailSComma:        true,
	emailSCloseBracket: true,
	emailSOpenBracket:  true,
	emailSGreaterThan:  true,
	emailSLowerThan:    true,
	emailSColon:        true,
	emailSSemicolon:    true,
	emailInvalid:       true,
}

// emailLocalPart is Parser\LocalPart.
type emailLocalPart struct {
	emailPartParser
	localPart string
}

// parse is LocalPart::parse().
func (p *emailLocalPart) parse() emailResult {
	p.lexer.clearRecorded()
	p.lexer.startRecording()

	for !p.lexer.current.isA(emailSAt) && !p.lexer.current.isA(emailSEmpty) {
		if p.hasDotAtStart() {
			return emailReasonDotAtStart
		}

		if p.lexer.current.isA(emailSDQuote) {
			if r := p.parseDoubleQuote(); r.isInvalid() {
				return r
			}
		}

		if p.lexer.current.isA(emailSOpenParenthesis) || p.lexer.current.isA(emailSCloseParenthesis) {
			if r := p.parseComments(); r.isInvalid() {
				return r
			}
		}

		if p.lexer.current.isA(emailSDot) && p.lexer.isNextToken(emailSDot) {
			return emailReasonConsecutiveDot
		}

		if p.lexer.current.isA(emailSDot) && p.lexer.isNextToken(emailSAt) {
			return emailReasonDotAtEnd
		}

		if r := p.validateEscaping(); r.isInvalid() {
			return r
		}

		if r := p.validateTokens(false); r.isInvalid() {
			return r
		}

		if r := p.parseLocalFWS(); r.isInvalid() {
			return r
		}

		p.lexer.moveNext()
	}

	p.lexer.stopRecording()
	p.localPart = strings.TrimRight(p.lexer.getAccumulatedValues(), "@")
	if len(p.localPart) > emailLocalPartLength {
		p.warnings = append(p.warnings, emailWarnLocalTooLong)
	}

	return emailValid
}

// validateTokens is LocalPart::validateTokens().
func (p *emailLocalPart) validateTokens(hasComments bool) emailResult {
	if emailLocalPartInvalidTokens[p.lexer.current.typ] {
		return emailReasonExpectingATEXT // "Invalid token found"
	}
	return emailValid
}

// parseLocalFWS is LocalPart::parseLocalFWS().
func (p *emailLocalPart) parseLocalFWS() emailResult {
	fws := &emailFoldingWhiteSpace{emailPartParser{lexer: p.lexer}}
	result := fws.parse()
	if result.isValid() {
		p.warnings = append(p.warnings, fws.warnings...)
	}
	return result
}

// hasDotAtStart is LocalPart::hasDotAtStart().
func (p *emailLocalPart) hasDotAtStart() bool {
	return p.lexer.current.isA(emailSDot) && p.lexer.getPrevious().isA(emailSEmpty)
}

// parseDoubleQuote is LocalPart::parseDoubleQuote().
func (p *emailLocalPart) parseDoubleQuote() emailResult {
	dq := &emailDoubleQuote{emailPartParser{lexer: p.lexer}}
	result := dq.parse()
	p.warnings = append(p.warnings, dq.warnings...)
	return result
}

// parseComments is LocalPart::parseComments().
func (p *emailLocalPart) parseComments() emailResult {
	c := &emailComment{emailPartParser: emailPartParser{lexer: p.lexer}, strategy: &emailLocalComment{}}
	result := c.parse()
	p.warnings = append(p.warnings, c.warnings...)
	return result
}

// validateEscaping is LocalPart::validateEscaping().
func (p *emailLocalPart) validateEscaping() emailResult {
	if !p.lexer.current.isA(emailSBackslash) {
		return emailValid
	}
	if p.lexer.isNextToken(emailGeneric) {
		return emailReasonExpectingATEXT // "Found ATOM after escaping"
	}
	return emailValid
}

// ---------------------------------------------------------------------------
// DomainPart

// emailDomainPart is Parser\DomainPart.
type emailDomainPart struct {
	emailPartParser
	domainPart string
	label      string
}

// parse is DomainPart::parse().
func (p *emailDomainPart) parse() emailResult {
	p.lexer.clearRecorded()
	p.lexer.startRecording()

	p.lexer.moveNext()

	if r := p.performDomainStartChecks(); r.isInvalid() {
		return r
	}

	if p.lexer.current.isA(emailSAt) {
		return emailReasonConsecutiveAt
	}

	if r := p.doParseDomainPart(); r.isInvalid() {
		return r
	}

	if r := p.checkEndOfDomain(); r.isInvalid() {
		return r
	}

	p.lexer.stopRecording()
	p.domainPart = p.lexer.getAccumulatedValues()

	if len(p.domainPart) > emailDomainMaxLength {
		return emailReasonDomainTooLong
	}

	return emailValid
}

// checkEndOfDomain is DomainPart::checkEndOfDomain().
func (p *emailDomainPart) checkEndOfDomain() emailResult {
	prev := p.lexer.getPrevious()
	if prev.isA(emailSDot) {
		return emailReasonDotAtEnd
	}
	if prev.isA(emailSHyphen) {
		return emailReasonDomainHyphened // "Hypen found at the end of the domain"
	}
	if p.lexer.current.isA(emailSSP) {
		return emailReasonCRLFAtTheEnd
	}
	return emailValid
}

// performDomainStartChecks is DomainPart::performDomainStartChecks().
func (p *emailDomainPart) performDomainStartChecks() emailResult {
	if r := p.checkInvalidTokensAfterAT(); r.isInvalid() {
		return r
	}
	if r := p.checkEmptyDomain(); r.isInvalid() {
		return r
	}
	if p.lexer.current.isA(emailSOpenParenthesis) {
		p.warnings = append(p.warnings, emailWarnDeprecatedComment)
	}
	return emailValid
}

// checkEmptyDomain is DomainPart::checkEmptyDomain().
func (p *emailDomainPart) checkEmptyDomain() emailResult {
	thereIsNoDomain := p.lexer.current.isA(emailSEmpty) ||
		(p.lexer.current.isA(emailSSP) && !p.lexer.isNextToken(emailGeneric))
	if thereIsNoDomain {
		return emailReasonNoDomainPart
	}
	return emailValid
}

// checkInvalidTokensAfterAT is DomainPart::checkInvalidTokensAfterAT().
func (p *emailDomainPart) checkInvalidTokensAfterAT() emailResult {
	if p.lexer.current.isA(emailSDot) {
		return emailReasonDotAtStart
	}
	if p.lexer.current.isA(emailSHyphen) {
		return emailReasonDomainHyphened // "After AT"
	}
	return emailValid
}

// parseComments is DomainPart::parseComments().
func (p *emailDomainPart) parseComments() emailResult {
	c := &emailComment{emailPartParser: emailPartParser{lexer: p.lexer}, strategy: emailDomainComment{}}
	result := c.parse()
	p.warnings = append(p.warnings, c.warnings...)
	return result
}

// doParseDomainPart is DomainPart::doParseDomainPart().
func (p *emailDomainPart) doParseDomainPart() emailResult {
	tldMissing := true
	hasComments := false
	domain := ""

	for {
		prev := p.lexer.getPrevious()

		if r := p.checkNotAllowedChars(p.lexer.current); r.isInvalid() {
			return r
		}

		if p.lexer.current.isA(emailSOpenParenthesis) || p.lexer.current.isA(emailSCloseParenthesis) {
			hasComments = true
			if r := p.parseComments(); r.isInvalid() {
				return r
			}
		}

		if r := p.checkConsecutiveDots(); r.isInvalid() {
			return r
		}

		if p.lexer.current.isA(emailSOpenBracket) {
			literalResult := p.parseDomainLiteral()
			p.addTLDWarnings(tldMissing)
			if literalResult.isInvalid() {
				return literalResult
			}
			p.lexer.moveNext()
			if !p.lexer.current.isA(emailSEmpty) {
				return emailReasonExpectingATEXT // "Unexpected data after domain literal"
			}
			return literalResult
		}

		if r := p.checkLabelLength(false); r.isInvalid() {
			return r
		}

		if r := p.parseFWS(); r.isInvalid() {
			return r
		}

		domain += p.lexer.current.value

		if p.lexer.current.isA(emailSDot) && p.lexer.isNextToken(emailGeneric) {
			tldMissing = false
		}

		if r := p.checkDomainPartExceptions(prev, hasComments); r.isInvalid() {
			return r
		}
		p.lexer.moveNext()

		if p.lexer.current.isA(emailSEmpty) {
			break
		}
	}

	if r := p.checkLabelLength(true); r.isInvalid() {
		return r
	}
	p.addTLDWarnings(tldMissing)

	p.domainPart = domain
	return emailValid
}

// checkNotAllowedChars is DomainPart::checkNotAllowedChars().
func (p *emailDomainPart) checkNotAllowedChars(token *emailToken) emailResult {
	if token.isA(emailSBackslash, emailSSlash) {
		return emailReasonCharNotAllowed
	}
	return emailValid
}

// parseDomainLiteral is DomainPart::parseDomainLiteral().
func (p *emailDomainPart) parseDomainLiteral() emailResult {
	if !p.lexer.find(emailSCloseBracket) {
		return emailReasonExpectingDomainLiteralClose
	}
	dl := &emailDomainLiteral{emailPartParser{lexer: p.lexer}}
	result := dl.parse()
	p.warnings = append(p.warnings, dl.warnings...)
	return result
}

// checkDomainPartExceptions is DomainPart::checkDomainPartExceptions().
func (p *emailDomainPart) checkDomainPartExceptions(prev *emailToken, hasComments bool) emailResult {
	if p.lexer.current.isA(emailSOpenBracket) && prev.typ != emailSAt {
		return emailReasonExpectingATEXT // "OPENBRACKET not after AT"
	}
	if p.lexer.current.isA(emailSHyphen) && p.lexer.isNextToken(emailSDot) {
		return emailReasonDomainHyphened // "Hypen found near DOT"
	}
	if p.lexer.current.isA(emailSBackslash) && p.lexer.isNextToken(emailGeneric) {
		return emailReasonExpectingATEXT // `Escaping following "ATOM"`
	}
	return p.validateTokens(hasComments)
}

// validateTokens is DomainPart::validateTokens().
func (p *emailDomainPart) validateTokens(hasComments bool) emailResult {
	switch p.lexer.current.typ {
	case emailGeneric, emailSHyphen, emailSDot:
		return emailValid
	case emailSOpenParenthesis, emailSCloseParenthesis:
		if hasComments {
			return emailValid
		}
	}
	return emailReasonExpectingATEXT // "Invalid token in domain: ..."
}

// checkLabelLength is DomainPart::checkLabelLength(). Note that after the
// first dot the label is reset to "" and then the dot itself is appended, so
// every label but the first is measured with its leading ".": a 63-octet
// label after a dot counts as 64 and is rejected (egulias behaviour, kept).
func (p *emailDomainPart) checkLabelLength(isEndOfDomain bool) emailResult {
	if p.lexer.current.isA(emailSDot) || isEndOfDomain {
		if emailIsLabelTooLong(p.label) {
			return emailReasonLabelTooLong
		}
		p.label = ""
	}
	p.label += p.lexer.current.value
	return emailValid
}

// emailIsLabelTooLong is DomainPart::isLabelTooLong().
func emailIsLabelTooLong(label string) bool {
	for i := 0; i < len(label); i++ {
		if label[i] >= 0x80 { // preg_match('/[^\x00-\x7F]/', $label)
			return emailIDNLabelTooLong(label)
		}
	}
	return len(label) > emailLabelMaxLength
}

// addTLDWarnings is DomainPart::addTLDWarnings().
func (p *emailDomainPart) addTLDWarnings(isTLDMissing bool) {
	if isTLDMissing {
		p.warnings = append(p.warnings, emailWarnTLD)
	}
}

// ---------------------------------------------------------------------------
// DoubleQuote

// emailDoubleQuote is Parser\DoubleQuote.
type emailDoubleQuote struct {
	emailPartParser
}

// parse is DoubleQuote::parse().
func (p *emailDoubleQuote) parse() emailResult {
	if r := p.checkDQUOTE(); r.isInvalid() {
		return r
	}

	special := map[int]bool{emailSCR: true, emailSHTab: true, emailSLF: true}
	invalid := map[int]bool{emailCNul: true, emailSHTab: true, emailSCR: true, emailSLF: true}

	setSpecialsWarning := true

	p.lexer.moveNext()

	for !p.lexer.current.isA(emailSDQuote) && !p.lexer.current.isA(emailSEmpty) {
		if special[p.lexer.current.typ] && setSpecialsWarning {
			p.warnings = append(p.warnings, emailWarnCFWSWithFWS)
			setSpecialsWarning = false
		}
		if p.lexer.current.isA(emailSBackslash) && p.lexer.isNextToken(emailSDQuote) {
			p.lexer.moveNext()
		}
		p.lexer.moveNext()

		if !p.escaped() && invalid[p.lexer.current.typ] {
			return emailReasonExpectingATEXT // "Expecting ATEXT between DQUOTE"
		}
	}

	prev := p.lexer.getPrevious()

	if prev.isA(emailSBackslash) {
		if r := p.checkDQUOTE(); r.isInvalid() {
			return r
		}
	}

	if !p.lexer.isNextToken(emailSAt) && !prev.isA(emailSBackslash) {
		return emailReasonExpectingATEXT // "Expecting ATEXT between DQUOTE"
	}

	return emailValid
}

// checkDQUOTE is DoubleQuote::checkDQUOTE().
func (p *emailDoubleQuote) checkDQUOTE() emailResult {
	previous := p.lexer.getPrevious()

	if p.lexer.isNextToken(emailGeneric) && previous.isA(emailGeneric) {
		return emailReasonExpectingATEXT // RFC 5322 3.2.4: quoted string should be a unit
	}

	if !p.lexer.find(emailSDQuote) {
		return emailReasonUnclosedQuotedString
	}
	p.warnings = append(p.warnings, emailWarnQuotedString)

	return emailValid
}

// ---------------------------------------------------------------------------
// Comment

// emailCommentStrategy is Parser\CommentStrategy\CommentStrategy.
type emailCommentStrategy interface {
	exitCondition(lexer *emailLexer, openedParenthesis int) bool
	endOfLoopValidations(lexer *emailLexer) emailResult
	getWarnings() []string
}

// emailDomainComment is CommentStrategy\DomainComment.
type emailDomainComment struct{}

func (emailDomainComment) exitCondition(lexer *emailLexer, openedParenthesis int) bool {
	return !(openedParenthesis == 0 && lexer.isNextToken(emailSDot))
}

func (emailDomainComment) endOfLoopValidations(lexer *emailLexer) emailResult {
	if !lexer.isNextToken(emailSDot) {
		return emailReasonExpectingATEXT // "DOT not found near CLOSEPARENTHESIS"
	}
	return emailValid
}

func (emailDomainComment) getWarnings() []string { return nil }

// emailLocalComment is CommentStrategy\LocalComment.
type emailLocalComment struct {
	warnings []string
}

func (*emailLocalComment) exitCondition(lexer *emailLexer, openedParenthesis int) bool {
	return !lexer.isNextToken(emailSAt)
}

func (c *emailLocalComment) endOfLoopValidations(lexer *emailLexer) emailResult {
	if !lexer.isNextToken(emailSAt) {
		return emailReasonExpectingATEXT // "ATEX is not expected after closing comments"
	}
	c.warnings = append(c.warnings, emailWarnCFWSNearAt)
	return emailValid
}

func (c *emailLocalComment) getWarnings() []string { return c.warnings }

// emailComment is Parser\Comment.
type emailComment struct {
	emailPartParser
	openedParenthesis int
	strategy          emailCommentStrategy
}

// parse is Comment::parse().
func (p *emailComment) parse() emailResult {
	if p.lexer.current.isA(emailSOpenParenthesis) {
		p.openedParenthesis++
		if p.noClosingParenthesis() {
			return emailReasonUnclosedComment
		}
	}

	if p.lexer.current.isA(emailSCloseParenthesis) {
		return emailReasonUnOpenedComment
	}

	p.warnings = append(p.warnings, emailWarnComment)

	moreTokens := true
	for p.strategy.exitCondition(p.lexer, p.openedParenthesis) && moreTokens {
		if p.lexer.isNextToken(emailSOpenParenthesis) {
			p.openedParenthesis++
		}
		p.warnEscaping()
		if p.lexer.isNextToken(emailSCloseParenthesis) {
			p.openedParenthesis--
		}
		moreTokens = p.lexer.moveNext()
	}

	if p.openedParenthesis >= 1 {
		return emailReasonUnclosedComment
	}
	if p.openedParenthesis < 0 {
		return emailReasonUnOpenedComment
	}

	finalValidations := p.strategy.endOfLoopValidations(p.lexer)

	p.warnings = append(p.warnings, p.strategy.getWarnings()...)

	return finalValidations
}

// warnEscaping is Comment::warnEscaping().
func (p *emailComment) warnEscaping() {
	if !p.lexer.current.isA(emailSBackslash) {
		return
	}
	if !p.lexer.isNextTokenAny(emailSSP, emailSHTab, emailCDel) {
		return
	}
	p.warnings = append(p.warnings, emailWarnQuotedPart)
}

// noClosingParenthesis is Comment::noClosingParenthesis().
func (p *emailComment) noClosingParenthesis() bool {
	return !p.lexer.find(emailSCloseParenthesis)
}

// ---------------------------------------------------------------------------
// FoldingWhiteSpace

// emailFoldingWhiteSpace is Parser\FoldingWhiteSpace.
type emailFoldingWhiteSpace struct {
	emailPartParser
}

// parse is FoldingWhiteSpace::parse().
func (p *emailFoldingWhiteSpace) parse() emailResult {
	if !p.isFWS() {
		return emailValid
	}

	previous := p.lexer.getPrevious()

	if r := p.checkCRLFInFWS(); r.isInvalid() {
		return r
	}

	if p.lexer.current.isA(emailSCR) {
		return emailReasonCRNoLF
	}

	if p.lexer.isNextToken(emailGeneric) && !previous.isA(emailSAt) {
		return emailReasonAtextAfterCFWS
	}

	if p.lexer.current.isA(emailSLF) || p.lexer.current.isA(emailCNul) {
		return emailReasonExpectingCTEXT
	}

	if p.lexer.isNextToken(emailSAt) || previous.isA(emailSAt) {
		p.warnings = append(p.warnings, emailWarnCFWSNearAt)
	} else {
		p.warnings = append(p.warnings, emailWarnCFWSWithFWS)
	}

	return emailValid
}

// checkCRLFInFWS is FoldingWhiteSpace::checkCRLFInFWS().
func (p *emailFoldingWhiteSpace) checkCRLFInFWS() emailResult {
	if !p.lexer.current.isA(emailCRLF) {
		return emailValid
	}
	if !p.lexer.isNextTokenAny(emailSSP, emailSHTab) {
		return emailReasonCRLFX2
	}
	// PHP repeats the same condition here to return CRLFAtTheEnd; it can
	// never be reached.
	return emailValid
}

// isFWS is FoldingWhiteSpace::isFWS().
func (p *emailFoldingWhiteSpace) isFWS() bool {
	if p.escaped() {
		return false
	}
	return p.lexer.current.isA(emailSSP, emailSHTab, emailSCR, emailSLF, emailCRLF)
}

// ---------------------------------------------------------------------------
// DomainLiteral
//
// Under NoRFCWarningsValidation a domain literal can never be valid: every
// path through DomainLiteral::parse() that returns ValidEmail records one of
// the AddressLiteral or DomainLiteral warnings. It is ported in full anyway
// so that the invalid/valid decisions match PHP step by step.

// emailIPv4Regex is DomainLiteral::IPV4_REGEX without its final "$".
//
// adapt: PCRE's "$" (no D modifier) also matches before a final "\n"; Go's
// matches only at the end of the text. emailMatchIPv4 emulates it. RE2 and
// PCRE both pick the leftmost match, and the pattern has no alternatives
// whose order matters for the leftmost start, so the matched text is the
// same.
var emailIPv4Regex = regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\z`)

// emailMatchIPv4 is preg_match(DomainLiteral::IPV4_REGEX, $s, $m) returning
// $m[0]. The pattern ends in a digit, so a match cannot end at the very end
// of a string whose last byte is "\n": the only way PCRE's "$" matches such a
// string is before that "\n", which is matching the string without it.
func emailMatchIPv4(s string) (string, bool) {
	s = strings.TrimSuffix(s, "\n")
	m := emailIPv4Regex.FindString(s) // the pattern cannot match ""
	return m, m != ""
}

// emailIPv6GroupRegex is preg_grep's '/^[0-9A-Fa-f]{0,4}$/' (with "$"
// emulated as in emailMatchIPv4).
var emailIPv6GroupRegex = regexp.MustCompile(`^[0-9A-Fa-f]{0,4}\z`)

// emailDomainLiteralObsoleteWarnings is DomainLiteral::OBSOLETE_WARNINGS.
var emailDomainLiteralObsoleteWarnings = []int{emailInvalid, emailCDel, emailSLF, emailSBackslash}

// emailDomainLiteral is Parser\DomainLiteral.
type emailDomainLiteral struct {
	emailPartParser
}

// parse is DomainLiteral::parse().
func (p *emailDomainLiteral) parse() emailResult {
	p.addTagWarnings()

	ipv6Tag := false
	addressLiteral := ""

	for {
		if p.lexer.current.isA(emailCNul) {
			return emailReasonExpectingDTEXT
		}

		p.addObsoleteWarnings()

		if p.lexer.isNextTokenAny(emailSOpenBracket, emailSOpenBracket) {
			return emailReasonExpectingDTEXT
		}

		if p.lexer.isNextTokenAny(emailSHTab, emailSSP, emailCRLF) {
			p.warnings = append(p.warnings, emailWarnCFWSWithFWS)
			p.parseFWS()
		}

		if p.lexer.isNextToken(emailSCR) {
			return emailReasonCRNoLF
		}

		if p.lexer.current.isA(emailSBackslash) {
			return emailReasonUnusualElements
		}
		if p.lexer.current.isA(emailSIPv6Tag) {
			ipv6Tag = true
		}

		if p.lexer.current.isA(emailSCloseBracket) {
			break
		}

		addressLiteral += p.lexer.current.value

		if !p.lexer.moveNext() {
			break
		}
	}

	addressLiteral = strings.ReplaceAll(addressLiteral, "[", "")
	isAddressLiteralIPv4 := p.checkIPV4Tag(addressLiteral)

	if !isAddressLiteralIPv4 {
		return emailValid
	}

	addressLiteral = p.convertIPv4ToIPv6(addressLiteral)

	if !ipv6Tag {
		p.warnings = append(p.warnings, emailWarnDomainLiteral)
		return emailValid
	}

	p.warnings = append(p.warnings, emailWarnAddressLiteral)

	p.checkIPV6Tag(addressLiteral, 8)

	return emailValid
}

// checkIPV6Tag is DomainLiteral::checkIPV6Tag().
func (p *emailDomainLiteral) checkIPV6Tag(addressLiteral string, maxGroups int) {
	prev := p.lexer.getPrevious()
	if prev.isA(emailSColon) {
		p.warnings = append(p.warnings, emailWarnIPV6ColonEnd)
	}

	ipv6 := ""
	if len(addressLiteral) > 5 { // substr($addressLiteral, 5)
		ipv6 = addressLiteral[5:]
	}
	// Daniel Marschall's new IPv6 testing strategy
	matchesIP := strings.Split(ipv6, ":")
	groupCount := len(matchesIP)
	colons := strings.Index(ipv6, "::")

	for _, group := range matchesIP {
		if !emailIPv6GroupRegex.MatchString(strings.TrimSuffix(group, "\n")) {
			p.warnings = append(p.warnings, emailWarnIPV6BadChar)
			break
		}
	}

	if colons == -1 {
		// We need exactly the right number of groups
		if groupCount != maxGroups {
			p.warnings = append(p.warnings, emailWarnIPV6GroupCount)
		}
		return
	}

	if colons != strings.LastIndex(ipv6, "::") {
		p.warnings = append(p.warnings, emailWarnIPV6DoubleColon)
		return
	}

	if colons == 0 || colons == len(ipv6)-2 {
		// RFC 4291 allows :: at the start or end of an address
		// with 7 other groups in addition
		maxGroups++
	}

	if groupCount > maxGroups {
		p.warnings = append(p.warnings, emailWarnIPV6MaxGroups)
	} else if groupCount == maxGroups {
		p.warnings = append(p.warnings, emailWarnIPV6Deprecated)
	}
}

// convertIPv4ToIPv6 is DomainLiteral::convertIPv4ToIPv6().
func (p *emailDomainLiteral) convertIPv4ToIPv6(addressLiteralIPv4 string) string {
	if m, ok := emailMatchIPv4(addressLiteralIPv4); ok {
		index := strings.LastIndex(addressLiteralIPv4, m) // (int) strrpos(): false becomes 0
		if index > 0 {
			return addressLiteralIPv4[:index] + "0:0"
		}
	}
	return addressLiteralIPv4
}

// checkIPV4Tag is DomainLiteral::checkIPV4Tag().
func (p *emailDomainLiteral) checkIPV4Tag(addressLiteral string) bool {
	if m, ok := emailMatchIPv4(addressLiteral); ok {
		if strings.LastIndex(addressLiteral, m) == 0 {
			p.warnings = append(p.warnings, emailWarnAddressLiteral)
			return false
		}
	}
	return true
}

// addObsoleteWarnings is DomainLiteral::addObsoleteWarnings().
func (p *emailDomainLiteral) addObsoleteWarnings() {
	if p.lexer.current.isA(emailDomainLiteralObsoleteWarnings...) {
		p.warnings = append(p.warnings, emailWarnObsoleteDTEXT)
	}
}

// addTagWarnings is DomainLiteral::addTagWarnings().
func (p *emailDomainLiteral) addTagWarnings() {
	if p.lexer.isNextToken(emailSColon) {
		p.warnings = append(p.warnings, emailWarnIPV6ColonStart)
	}
	if p.lexer.isNextToken(emailSIPv6Tag) {
		lexer := p.lexer.clone()
		lexer.moveNext()
		if lexer.isNextToken(emailSDoubleColon) {
			p.warnings = append(p.warnings, emailWarnIPV6ColonStart)
		}
	}
}
