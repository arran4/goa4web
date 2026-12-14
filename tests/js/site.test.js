const fs = require('fs');
const path = require('path');
const { TextEncoder } = require('util');

// Mock DOM
global.Node = {
    TEXT_NODE: 3,
    ELEMENT_NODE: 1
};

global.TextEncoder = TextEncoder;

class MockNode {
    constructor(type, content = "", tagName = "") {
        this.nodeType = type;
        this._textContent = content;
        this.tagName = tagName;
        this.childNodes = [];
        this.parentElement = null;
        this.attributes = {};
        this.classList = {
            _classes: new Set(),
            contains: (c) => this.classList._classes.has(c),
            add: (...c) => c.forEach(x => this.classList._classes.add(x)),
            remove: (...c) => c.forEach(x => this.classList._classes.delete(x)),
        };
    }

    get textContent() {
        if (this.nodeType === Node.TEXT_NODE) {
            return this._textContent;
        }
        let text = "";
        for (const child of this.childNodes) {
            text += child.textContent;
        }
        return text;
    }
    set textContent(val) {
        this._textContent = val;
    }

    get id() { return this.attributes['id'] || ''; }
    set id(val) { this.attributes['id'] = val; }

    get className() { return Array.from(this.classList._classes).join(' '); }
    set className(val) {
        this.classList._classes = new Set(val.split(/\s+/).filter(Boolean));
    }

    appendChild(child) {
        child.parentElement = this;
        this.childNodes.push(child);
    }

    get parentNode() { return this.parentElement; }

    hasAttribute(name) {
        return name in this.attributes;
    }

    getAttribute(name) {
        if (name === 'class') return this.className;
        return this.attributes[name];
    }

    setAttribute(name, value) {
        this.attributes[name] = value;
        if (name === 'class') {
            this.className = value;
        }
    }

    closest(selector) {
        let cur = this;
        while (cur) {
            if (cur.nodeType === Node.ELEMENT_NODE && cur._matches(selector)) {
                return cur;
            }
            cur = cur.parentElement;
        }
        return null;
    }

    _matches(selector) {
        const parts = selector.split(',').map(s => s.trim());
        return parts.some(p => {
            const tokens = p.split(/\s*>\s*|\s+/).filter(Boolean);
            const last = tokens[tokens.length - 1];
            if (last.startsWith('.')) return this.classList.contains(last.substring(1));
            if (last.startsWith('#')) return this.id === last.substring(1);
            if (last.includes('[id^="comment-"]')) {
                return (this.tagName.toLowerCase() === 'div' || !this.tagName) && this.id.startsWith('comment-');
            }
            if (/^[a-zA-Z0-9]+$/.test(last)) {
                return this.tagName.toLowerCase() === last.toLowerCase();
            }
            return false;
        });
    }

    contains(node) {
        if (!node) return false;
        let cur = node;
        while (cur) {
            if (cur === this) return true;
            cur = cur.parentElement;
        }
        return false;
    }

    querySelectorAll(selector) {
        const results = [];
        const walk = (node) => {
            for (const child of node.childNodes) {
                if (child.nodeType === Node.ELEMENT_NODE) {
                    if (child._matches(selector)) {
                        results.push(child);
                    }
                    walk(child);
                }
            }
        };
        walk(this);
        return results;
    }

    querySelector(selector) {
        const all = this.querySelectorAll(selector);
        return all.length > 0 ? all[0] : null;
    }
}

global.document = {
    addEventListener: () => {},
    body: {
        addEventListener: () => {}
    }
};
global.window = global;
global.navigator = { clipboard: { writeText: () => Promise.resolve() } };

// Load site.js
const siteJsPath = path.join(__dirname, '../../core/templates/assets/site.js');
const siteJsContent = fs.readFileSync(siteJsPath, 'utf8');
eval(siteJsContent);

// The editor only changes the selected channel and skips disabled controls.
{
    const checkbox = (channel, checked = false, disabled = false) => ({
        value: `pattern|${channel}`, checked, disabled, closest: () => table,
    });
    const inSite = checkbox('internal');
    const email = checkbox('email');
    const disabled = checkbox('internal', false, true);
    const table = {querySelectorAll: () => [inSite, email, disabled]};
    const another = checkbox('internal');
    const button = {
        hidden: true, dataset: {subscriptionChannel: 'internal', subscriptionSelection: 'all'},
        closest: () => table,
    };
    let click;
    const form = {
        querySelectorAll: (selector) => selector.startsWith('[data-') ? [button] : [inSite, email, disabled, another],
        addEventListener: (type, callback) => { if (type === 'click') click = callback; },
    };
    setupSubscriptionEditor(form);
    assert(!button.hidden, 'script makes bulk selectors available');
    click({target: {closest: () => button}});
    assert(inSite.checked && !email.checked && !disabled.checked && !another.checked, 'table bulk selection respects channel and scope');
    button.dataset.subscriptionSelection = 'invert';
    click({target: {closest: () => button}});
    assert(!inSite.checked, 'invert updates the mutable checkbox');
    button.closest = () => null;
    button.dataset.subscriptionSelection = 'all';
    click({target: {closest: () => button}});
    assert(inSite.checked && another.checked && !disabled.checked, 'form bulk selection spans its tables');
}

// Tests
function assert(condition, message) {
    if (!condition) {
        console.error("FAIL:", message);
        process.exit(1);
    } else {
        console.log("PASS:", message);
    }
}

console.log("Running JS Tests...");

// Test 1: Simple text in a span with start-pos
// <span data-start-pos="10">Hello</span>
// Select "ll" (offset 2). Expected: 10 + 2 = 12.
const span1 = new MockNode(Node.ELEMENT_NODE);
span1.setAttribute('data-start-pos', '10');
const text1 = new MockNode(Node.TEXT_NODE, "Hello");
span1.appendChild(text1);

const res1 = calculateSourceOffset(text1, 2);
assert(res1 === 12, `Simple text offset. Got ${res1}, want 12`);

// Test 2: Multi-byte characters (Emoji)
// <span data-start-pos="100">😀Hello</span>
// Emoji is 4 bytes.
// Select "H" (offset 2 in UTF-16, because 😀 is 2 chars).
// textContent: "\uD83D\uDE00Hello"
// prefix: "😀" (2 chars).
// byteLen of "😀" is 4.
// Expected: 100 + 4 = 104.
const span2 = new MockNode(Node.ELEMENT_NODE);
span2.setAttribute('data-start-pos', '100');
const text2 = new MockNode(Node.TEXT_NODE, "😀Hello");
span2.appendChild(text2);

// Offset of 'H' in "😀Hello" is 2 (surrogate pair counts as 2)
const res2 = calculateSourceOffset(text2, 2);
assert(res2 === 104, `Emoji offset. Got ${res2}, want 104`);

// Test 3: Element selection (offset into childNodes)
// <div data-start-pos="50"><span data-start-pos="60">Child</span></div>
// Select div at offset 0 (before span).
// Should return start pos of child 0 -> 60.
const div3 = new MockNode(Node.ELEMENT_NODE);
div3.setAttribute('data-start-pos', '50');
const span3 = new MockNode(Node.ELEMENT_NODE);
span3.setAttribute('data-start-pos', '60');
div3.appendChild(span3);

const res3 = calculateSourceOffset(div3, 0);
assert(res3 === 60, `Element start offset. Got ${res3}, want 60`);

// Test 4: Fallback to ancestor
// <div data-start-pos="200"><span>Text</span></div>
// Select "Text" offset 0.
// Span has no data-pos. Parent has 200.
// Should return 200.
const div4 = new MockNode(Node.ELEMENT_NODE);
div4.setAttribute('data-start-pos', '200');
const span4 = new MockNode(Node.ELEMENT_NODE); // No pos
div4.appendChild(span4);
const text4 = new MockNode(Node.TEXT_NODE, "Text");
span4.appendChild(text4);

const res4 = calculateSourceOffset(text4, 0);
assert(res4 === 200, `Ancestor fallback. Got ${res4}, want 200`);

// Test 5: End pos
// <div data-end-pos="300"></div>
// Offset 0 (no children).
// Logic: if offset < childNodes.length ... else use end-pos.
// childNodes is empty. 0 is not < 0.
// So returns data-end-pos.
const div5 = new MockNode(Node.ELEMENT_NODE);
div5.setAttribute('data-end-pos', '300');
const res5 = calculateSourceOffset(div5, 0);
assert(res5 === 300, `End pos. Got ${res5}, want 300`);

// Test 6: Text after a rendered <br> inside one annotated span.
// <span data-start-pos="0" data-end-pos="11">Hello<br>World</span>
// Select "Wo" in the second text node. Expected: 0 + len("Hello\nWo") = 8.
const span6 = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
span6.setAttribute('data-start-pos', '0');
span6.setAttribute('data-end-pos', '11');
const text6a = new MockNode(Node.TEXT_NODE, "Hello");
const br6 = new MockNode(Node.ELEMENT_NODE, "", "BR");
const text6b = new MockNode(Node.TEXT_NODE, "World");
span6.appendChild(text6a);
span6.appendChild(br6);
span6.appendChild(text6b);

const res6 = calculateSourceOffset(text6b, 2);
assert(res6 === 8, `Text after br offset. Got ${res6}, want 8`);

// Test 7: Element boundary after a <br> inside one annotated span.
// Boundary before "World" should account for "Hello\n".
const res7 = calculateSourceOffset(span6, 2);
assert(res7 === 6, `Element boundary after br. Got ${res7}, want 6`);

// Test 8: Text after an annotated inline sibling should use the sibling's source length.
// <span data-start-pos="10"><strong data-start-pos="10" data-end-pos="14">Bold</strong> tail</span>
const span8 = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
span8.setAttribute('data-start-pos', '10');
span8.setAttribute('data-end-pos', '19');
const strong8 = new MockNode(Node.ELEMENT_NODE, "", "STRONG");
strong8.setAttribute('data-start-pos', '10');
strong8.setAttribute('data-end-pos', '14');
const strongText8 = new MockNode(Node.TEXT_NODE, "Bold");
const tail8 = new MockNode(Node.TEXT_NODE, " tail");
strong8.appendChild(strongText8);
span8.appendChild(strong8);
span8.appendChild(tail8);

const res8 = calculateSourceOffset(tail8, 3);
assert(res8 === 17, `Text after annotated sibling. Got ${res8}, want 17`);

// Test 9: Text after an annotated image should use the image's source length.
// <span data-start-pos="0"><img data-start-pos="1" data-end-pos="2">b</span>
const span9 = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
span9.setAttribute('data-start-pos', '0');
span9.setAttribute('data-end-pos', '3');
const text9a = new MockNode(Node.TEXT_NODE, "a");
const img9 = new MockNode(Node.ELEMENT_NODE, "", "IMG");
img9.setAttribute('data-start-pos', '1');
img9.setAttribute('data-end-pos', '2');
const text9b = new MockNode(Node.TEXT_NODE, "b");
span9.appendChild(text9a);
span9.appendChild(img9);
span9.appendChild(text9b);

const res9 = calculateSourceOffset(text9b, 1);
assert(res9 === 3, `Text after annotated image. Got ${res9}, want 3`);

const res10 = calculateSourceOffset(span9, 1);
assert(res10 === 1, `Boundary before annotated image. Got ${res10}, want 1`);

const res11 = calculateSourceOffset(span9, 2);
assert(res11 === 2, `Boundary after annotated image. Got ${res11}, want 2`);

console.log("All JS tests passed.");

console.log("Running A4Code Converter Tests...");

const a4codeJsPath_test = path.join(__dirname, '../../core/templates/assets/a4code.js');
let a4codeJsContent_test = fs.readFileSync(a4codeJsPath_test, 'utf8');

a4codeJsContent_test = a4codeJsContent_test.replace('(function(global) {', '');
a4codeJsContent_test = a4codeJsContent_test.replace('})(this);', '');

eval(a4codeJsContent_test);

function assertEqual(actual, expected, msg) {
    if (actual !== expected) {
        console.error(`FAIL: ${msg}`);
        console.error(`Expected:`);
        console.error(JSON.stringify(expected));
        console.error(`Actual:`);
        console.error(JSON.stringify(actual));
        process.exit(1);
    }
}

let md1 = "**bold text**";
let a4_1 = A4Code.markdownToA4Code(md1);
assertEqual(a4_1, "[b bold text]", "Bold markdown to a4code");

let a4_2 = "[b bold text]";
let md2 = A4Code.a4codeToMarkdown(a4_2);
assertEqual(md2, "**bold text**", "Bold a4code to markdown");

let md3 = "Some text\n| col1 | col2 |\n|---|---|\n| val1 | val2 |\nMore text";
let a4_3 = A4Code.markdownToA4Code(md3);
let expected_a4_3 = "Some text\n[code]\n| col1 | col2 |\n|---|---|\n| val1 | val2 |\n[/code]\nMore text";
assertEqual(a4_3, expected_a4_3, "Markdown table wrapped in code block");

let a4_4 = "Some text\n[code]\n| col1 | col2 |\n|---|---|\n| val1 | val2 |\n[/code]\nMore text";
let md4 = A4Code.a4codeToMarkdown(a4_4);
let expected_md4 = "Some text\n\n| col1 | col2 |\n|---|---|\n| val1 | val2 |\n\nMore text";
assertEqual(md4, expected_md4, "A4Code table unwrapped in markdown");

console.log("All Converter Tests Passed!");

let md5 = "# Header 1";
let a4_5 = A4Code.markdownToA4Code(md5);
assertEqual(a4_5, "[h1]Header 1[/h1]", "H1 to a4code");

let a4_6 = "[h2]Header 2[/h2]";
let md6 = A4Code.a4codeToMarkdown(a4_6);
assertEqual(md6, "## Header 2\n", "H2 to md");

let md7 = "> Quote line 1\n> Quote line 2";
let a4_7 = A4Code.markdownToA4Code(md7);
assertEqual(a4_7, "[quote]Quote line 1\nQuote line 2[/quote]", "Quote to a4code");

let a4_8 = "[quote]Quote line 1\nQuote line 2[/quote]";
let md8_res = A4Code.a4codeToMarkdown(a4_8);
assertEqual(md8_res, "> Quote line 1\n> Quote line 2", "Quote to md");

console.log("Running Quote Boundary Selection Tests...");

// Helper to construct a mock comment element tree
function createMockComment(commentId, authorName, commentText) {
    const comment = new MockNode(Node.ELEMENT_NODE, "", "DIV");
    comment.classList.add("comment");
    comment.id = "c" + commentId;

    const aside = new MockNode(Node.ELEMENT_NODE, "", "ASIDE");
    aside.classList.add("author");
    const username = new MockNode(Node.ELEMENT_NODE, "", "DIV");
    username.classList.add("username");
    const usernameText = new MockNode(Node.TEXT_NODE, authorName);
    username.appendChild(usernameText);
    aside.appendChild(username);
    comment.appendChild(aside);

    const section = new MockNode(Node.ELEMENT_NODE, "", "SECTION");
    section.classList.add("body");

    const contentDiv = new MockNode(Node.ELEMENT_NODE, "", "DIV");
    contentDiv.id = "comment-" + commentId;
    const bodyText = new MockNode(Node.TEXT_NODE, commentText);
    contentDiv.appendChild(bodyText);
    section.appendChild(contentDiv);

    const footer = new MockNode(Node.ELEMENT_NODE, "", "FOOTER");
    const quoteActions = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
    quoteActions.classList.add("quote-actions");
    const quoteSelected = new MockNode(Node.ELEMENT_NODE, "", "A");
    quoteSelected.classList.add("quote-link");
    quoteSelected.setAttribute("data-quote-type", "selected");
    quoteSelected.setAttribute("data-comment-id", String(commentId));
    const quoteText = new MockNode(Node.TEXT_NODE, "QUOTE SELECTED");
    quoteSelected.appendChild(quoteText);
    quoteActions.appendChild(quoteSelected);
    footer.appendChild(quoteActions);
    section.appendChild(footer);

    comment.appendChild(section);

    return {
        comment,
        aside,
        usernameText,
        section,
        contentDiv,
        bodyText,
        footer,
        quoteText
    };
}

const c1 = createMockComment(101, "Alice", "Hello world from comment 101");
const c2 = createMockComment(102, "Bob", "Another comment 102");

// Test getCommentContentElement
assert(getCommentContentElement(c1.bodyText) === c1.contentDiv, "getCommentContentElement on text inside comment content");
assert(getCommentContentElement(c1.contentDiv) === c1.contentDiv, "getCommentContentElement on content div directly");
assert(getCommentContentElement(c1.usernameText) === null, "getCommentContentElement on author username should be null");
assert(getCommentContentElement(c1.aside) === null, "getCommentContentElement on author aside should be null");
assert(getCommentContentElement(c1.quoteText) === null, "getCommentContentElement on footer actions should be null");
assert(getCommentContentElement(c1.footer) === null, "getCommentContentElement on footer should be null");

// Test getValidSelectedComment
// 1. Valid selection wholly inside c1 content
const validSelection = {
    isCollapsed: false,
    rangeCount: 1,
    getRangeAt: () => ({
        startContainer: c1.bodyText,
        startOffset: 0,
        endContainer: c1.bodyText,
        endOffset: 5,
        commonAncestorContainer: c1.bodyText
    })
};
const validResult = getValidSelectedComment(validSelection);
assert(validResult !== null, "Valid selection should return result");
assert(validResult.comment === c1.comment, "Valid selection should identify c1.comment");
assert(validResult.contentElement === c1.contentDiv, "Valid selection should identify c1.contentDiv");

// 2. Collapsed selection
const collapsedSelection = {
    isCollapsed: true,
    rangeCount: 1,
    getRangeAt: () => ({
        startContainer: c1.bodyText,
        startOffset: 0,
        endContainer: c1.bodyText,
        endOffset: 0,
        commonAncestorContainer: c1.bodyText
    })
};
assert(getValidSelectedComment(collapsedSelection) === null, "Collapsed selection should return null");

// 3. Selection starting in author metadata and ending in comment content
const authorToContentSelection = {
    isCollapsed: false,
    rangeCount: 1,
    getRangeAt: () => ({
        startContainer: c1.usernameText,
        startOffset: 0,
        endContainer: c1.bodyText,
        endOffset: 5,
        commonAncestorContainer: c1.comment
    })
};
assert(getValidSelectedComment(authorToContentSelection) === null, "Author to content selection should return null");

// 4. Selection starting in comment content and ending in footer
const contentToFooterSelection = {
    isCollapsed: false,
    rangeCount: 1,
    getRangeAt: () => ({
        startContainer: c1.bodyText,
        startOffset: 0,
        endContainer: c1.quoteText,
        endOffset: 3,
        commonAncestorContainer: c1.section
    })
};
assert(getValidSelectedComment(contentToFooterSelection) === null, "Content to footer selection should return null");

// 5. Selection crossing between two different comments
const crossCommentSelection = {
    isCollapsed: false,
    rangeCount: 1,
    getRangeAt: () => ({
        startContainer: c1.bodyText,
        startOffset: 0,
        endContainer: c2.bodyText,
        endOffset: 5,
        commonAncestorContainer: new MockNode(Node.ELEMENT_NODE, "", "BODY")
    })
};
assert(getValidSelectedComment(crossCommentSelection) === null, "Cross-comment selection should return null");

console.log("All Quote Boundary Selection Tests Passed!");

console.log("Running Forum Filter JS Tests...");

const forumJsPath = path.join(__dirname, '../../handlers/forum/forum.js');
const forumJsContent = fs.readFileSync(forumJsPath, 'utf8');

// Extract the parser and evaluate functions from forum.js
let forumScope = {};
(function() {
    const fnStr = forumJsContent
        .replace(/document\.addEventListener\('DOMContentLoaded',\s*\(\)\s*=>\s*\{/, '(function() {')
        .replace(/const labelFilter = document\.querySelector\('\.label-filter'\);[\s\S]*$/, 'return { tokenize, parse, evaluateAST, getFilterClickTarget }; })()');
    forumScope = eval(fnStr);
})();

const { tokenize, parse, evaluateAST, getFilterClickTarget } = forumScope;

// Test forum filtering across labels, participants, posters, topics
const labels = ["announcement", "help"];
const participants = ["alice", "bob"];
const posters = ["charlie"];
const topics = ["general discussion"];

function testFilterMatch(query, expected, desc) {
    const tokens = tokenize(query);
    const ast = parse(tokens);
    const matched = evaluateAST(ast, labels, participants, posters, topics);
    assert(matched === expected, `${desc} (query: "${query}"). Got ${matched}, want ${expected}`);
}

testFilterMatch("label:announcement", true, "Match existing label");
testFilterMatch("label:bug", false, "Reject non-existing label");
testFilterMatch("poster:charlie", true, "Match existing poster");
testFilterMatch("poster:alice", false, "Reject non-existing poster");
testFilterMatch("participant:alice", true, "Match existing participant");
testFilterMatch("participant:david", false, "Reject non-existing participant");
testFilterMatch("topic:\"general discussion\"", true, "Match existing topic with quotes");
testFilterMatch("topic:rules", false, "Reject non-existing topic");
testFilterMatch("poster:charlie topic:general", true, "Match implicit AND");
testFilterMatch("poster:charlie (label:help OR label:announcement)", true, "Match compound AND with OR");
testFilterMatch("poster:alice OR poster:charlie", true, "Match compound OR");
testFilterMatch("poster:alice OR topic:missing", false, "Reject failed OR");

console.log("All Forum Filter JS Tests Passed!");

console.log("Running Forum Filter DOM Fixture Integration Tests...");

function filterItemWithQuery(item, query) {
    const labels = item.querySelectorAll('.label').map(el => el.textContent.toLowerCase());
    const participants = item.querySelectorAll('.participant').map(el => el.textContent.toLowerCase());
    const posters = item.querySelectorAll('.poster-name').map(el => el.textContent.toLowerCase());
    const topics = item.querySelectorAll('.topic-name-search').map(el => el.textContent.toLowerCase());
    const ast = parse(tokenize(query));
    return evaluateAST(ast, labels, participants, posters, topics);
}

// 1. Fixture: Topic item in tableTopics.gohtml
const topicItem = new MockNode(Node.ELEMENT_NODE, "", "LI");
topicItem.classList.add("topic-item");
const topicNameDiv = new MockNode(Node.ELEMENT_NODE, "", "DIV");
topicNameDiv.classList.add("topic-name");

const topicLink = new MockNode(Node.ELEMENT_NODE, "", "A");
topicLink.classList.add("topic-name-search");
topicLink.appendChild(new MockNode(Node.TEXT_NODE, "Community Guidelines"));
topicNameDiv.appendChild(topicLink);

const topicLabel = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
topicLabel.classList.add("label");
topicLabel.appendChild(new MockNode(Node.TEXT_NODE, "rules"));
topicNameDiv.appendChild(topicLabel);

const part1 = new MockNode(Node.ELEMENT_NODE, "", "A");
part1.classList.add("participant");
part1.appendChild(new MockNode(Node.TEXT_NODE, "mod_alice"));
topicNameDiv.appendChild(part1);

const part2 = new MockNode(Node.ELEMENT_NODE, "", "A");
part2.classList.add("participant");
part2.appendChild(new MockNode(Node.TEXT_NODE, "admin_bob"));
topicNameDiv.appendChild(part2);

topicItem.appendChild(topicNameDiv);

const lastReplyDiv = new MockNode(Node.ELEMENT_NODE, "", "DIV");
lastReplyDiv.classList.add("last-reply");
const posterStrong = new MockNode(Node.ELEMENT_NODE, "", "STRONG");
posterStrong.classList.add("poster-name");
posterStrong.appendChild(new MockNode(Node.TEXT_NODE, "poster_charlie"));
lastReplyDiv.appendChild(posterStrong);
topicItem.appendChild(lastReplyDiv);

assert(filterItemWithQuery(topicItem, "topic:\"community guidelines\"") === true, "DOM fixture topic prefix match");
assert(filterItemWithQuery(topicItem, "label:rules") === true, "DOM fixture label prefix match");
assert(filterItemWithQuery(topicItem, "participant:mod_alice") === true, "DOM fixture participant prefix match");
assert(filterItemWithQuery(topicItem, "poster:poster_charlie") === true, "DOM fixture poster prefix match");
assert(filterItemWithQuery(topicItem, "guidelines") === true, "DOM fixture unprefixed topic match");
assert(filterItemWithQuery(topicItem, "rules") === true, "DOM fixture unprefixed label match");
assert(filterItemWithQuery(topicItem, "admin_bob") === true, "DOM fixture unprefixed participant match");
assert(filterItemWithQuery(topicItem, "poster_charlie") === true, "DOM fixture unprefixed poster match");
assert(filterItemWithQuery(topicItem, "topic:missing") === false, "DOM fixture non-matching topic");
assert(filterItemWithQuery(topicItem, "poster:mod_alice") === false, "DOM fixture participant searched as poster should fail");
assert(filterItemWithQuery(topicItem, "participant:poster_charlie") === false, "DOM fixture poster searched as participant should fail");
assert(getFilterClickTarget(topicLink) === null, "Topic title click remains navigation-only");
assert(getFilterClickTarget(part1) === part1, "Participant click remains filterable");

// 2. Fixture: Unread thread item in unread.gohtml
const unreadThread = new MockNode(Node.ELEMENT_NODE, "", "DIV");
unreadThread.classList.add("thread");
const unreadHeader = new MockNode(Node.ELEMENT_NODE, "", "DIV");
unreadHeader.classList.add("thread-meta");

const unreadFirstPoster = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
unreadFirstPoster.classList.add("poster-name");
unreadFirstPoster.classList.add("first");
unreadFirstPoster.appendChild(new MockNode(Node.TEXT_NODE, "alice_starter"));
unreadHeader.appendChild(unreadFirstPoster);

const unreadTopicStrong = new MockNode(Node.ELEMENT_NODE, "", "STRONG");
unreadTopicStrong.classList.add("topic-name-search");
unreadTopicStrong.appendChild(new MockNode(Node.TEXT_NODE, "Secret Meeting"));
unreadHeader.appendChild(unreadTopicStrong);

const unreadParticipant = new MockNode(Node.ELEMENT_NODE, "", "A");
unreadParticipant.classList.add("participant");
unreadParticipant.appendChild(new MockNode(Node.TEXT_NODE, "bob_invited"));
unreadHeader.appendChild(unreadParticipant);
unreadThread.appendChild(unreadHeader);

const unreadFooter = new MockNode(Node.ELEMENT_NODE, "", "DIV");
unreadFooter.classList.add("thread-meta");
const unreadLastPoster = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
unreadLastPoster.classList.add("poster-name");
unreadLastPoster.classList.add("last");
unreadLastPoster.appendChild(new MockNode(Node.TEXT_NODE, "charlie_latest"));
unreadFooter.appendChild(unreadLastPoster);
unreadThread.appendChild(unreadFooter);

assert(filterItemWithQuery(unreadThread, "poster:alice_starter") === true, "Unread thread first poster match");
assert(filterItemWithQuery(unreadThread, "poster:charlie_latest") === true, "Unread thread last poster match");
assert(filterItemWithQuery(unreadThread, "topic:\"secret meeting\"") === true, "Unread thread topic match");
assert(filterItemWithQuery(unreadThread, "participant:bob_invited") === true, "Unread thread participant match");
assert(filterItemWithQuery(unreadThread, "secret poster:alice_starter") === true, "Unread thread compound search");
assert(filterItemWithQuery(unreadThread, "label:missing") === false, "Unread thread non-existent label search");

// 3. Fixture: Topic threads item in topicThreads.gohtml
const topicThread = new MockNode(Node.ELEMENT_NODE, "", "DIV");
topicThread.classList.add("thread");
const thMeta1 = new MockNode(Node.ELEMENT_NODE, "", "DIV");
thMeta1.classList.add("thread-meta");
const thFirst = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
thFirst.classList.add("poster-name");
thFirst.classList.add("first");
thFirst.appendChild(new MockNode(Node.TEXT_NODE, "thread_author"));
thMeta1.appendChild(thFirst);
topicThread.appendChild(thMeta1);

const thMeta2 = new MockNode(Node.ELEMENT_NODE, "", "DIV");
thMeta2.classList.add("thread-meta");
const thLast = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
thLast.classList.add("poster-name");
thLast.classList.add("last");
thLast.appendChild(new MockNode(Node.TEXT_NODE, "thread_replier"));
thMeta2.appendChild(thLast);
const thLabel = new MockNode(Node.ELEMENT_NODE, "", "SPAN");
thLabel.classList.add("label");
thLabel.appendChild(new MockNode(Node.TEXT_NODE, "feedback"));
thMeta2.appendChild(thLabel);
topicThread.appendChild(thMeta2);

assert(filterItemWithQuery(topicThread, "poster:thread_author") === true, "Topic thread first poster match");
assert(filterItemWithQuery(topicThread, "poster:thread_replier") === true, "Topic thread last poster match");
assert(filterItemWithQuery(topicThread, "label:feedback") === true, "Topic thread label match");
assert(filterItemWithQuery(topicThread, "feedback poster:thread_author") === true, "Topic thread compound match");
assert(filterItemWithQuery(topicThread, "poster:unknown") === false, "Topic thread unknown poster");

console.log("All Forum Filter DOM Fixture Integration Tests Passed!");



// --- pasteimg.js Tests ---
console.log("Running pasteimg.js Tests...");
{
    const fs = require('fs');
    const pasteimgCode = fs.readFileSync('./core/templates/assets/pasteimg.js', 'utf8');

    // Make global mock objects
    const _originalDoc = global.document;
    const _originalWin = global.window;

    global.document = {
        querySelectorAll: () => [],
        querySelector: () => null,
        createElement: () => ({}),
        addEventListener: () => {}
    };
    global.window = {
        addEventListener: () => {},
        scrollX: 0,
        scrollY: 0,
        scrollTo: () => {}
    };
    global.FileReader = class { readAsDataURL(){} };
    global.FormData = class { append(){} };
    global.XMLHttpRequest = class {
        open() {}
        send() {}
        setRequestHeader() {}
        get upload() { return { addEventListener: () => {} }; }
    };
    global.uuidv4 = () => 'test-uuid';

    // Inject functions into global scope
    const scriptToRun = pasteimgCode.replace(
        /function isEscaped\(text, index\) {/,
        'global.isEscaped = isEscaped; global.isInsideCodeBlock = isInsideCodeBlock; global.escapeCodeBlockContent = escapeCodeBlockContent; global.handleTextPaste = handleTextPaste; global.handlePaste = handlePaste; global.handleUrlPaste = handleUrlPaste; function isEscaped(text, index) {'
    );

    try {
        eval(scriptToRun);
    } catch(e) {
        console.error("Failed to eval pasteimg.js:", e);
    }

    // 0. Parity Tests
    // 0. Parity Tests
    const checkParity = (actual, expected, msg) => {
        if (actual !== expected) {
            throw new Error("FAIL: " + msg + " (Got: " + actual + ", Want: " + expected + ")");
        }
    };
    checkParity(global.isInsideCodeBlock("[code \n"), true, "[code is detected");
    checkParity(global.isInsideCodeBlock("\\[code \n"), false, "escaped \\[code is NOT detected");
    checkParity(global.isInsideCodeBlock("\\\\\[code \n"), true, "double escaped \\\\\[code is detected");
    checkParity(global.isInsideCodeBlock("[code]"), true, "[code] leaves it open");

    checkParity(global.isInsideCodeBlock("[code  ]"), false, "[code  ] spaces close block because second space is code content and ] terminates it");
    checkParity(global.isInsideCodeBlock("[code =]"), false, "[code =] closes because skipArgPrefix only consumes space, and = is code content before ]");
    checkParity(global.isInsideCodeBlock("[codein go=l"), false, "[codein go=l caret is still in arg");
    checkParity(global.isInsideCodeBlock("[codein go=lang ]"), false, "[codein go=lang ] is closed by terminating ]");
    checkParity(global.isInsideCodeBlock("[codein go=lang \n"), true, "[codein go=lang \n leaves it open");

    checkParity(global.isInsideCodeBlock("[code] text ]"), false, "closing bracket terminates block");
    checkParity(global.isInsideCodeBlock("[code] text \\]"), true, "escaped bracket doesn't terminate");
    checkParity(global.isInsideCodeBlock("[code] text \\\\\]"), false, "double escaped bracket terminates");
    checkParity(global.escapeCodeBlockContent("text ] text"), "text \\] text", "escapes unescaped ]");

    checkParity(global.isInsideCodeBlock("[CODE \n"), true, "[CODE is detected");
    checkParity(global.isInsideCodeBlock("[CoDe]"), true, "[CoDe] leaves it open");
    checkParity(global.isInsideCodeBlock("[codein \"go\" \n"), true, "[codein \"go\" \n] leaves it open");
    checkParity(global.isInsideCodeBlock("[codein go \n"), true, "[codein go \n] leaves it open");
    checkParity(global.isInsideCodeBlock("[codein \"g\\]o\" \n"), true, "[codein \"g\\]o\" \n] escapes inside quotes and leaves it open");
    checkParity(global.isInsideCodeBlock("[codein \"go\"]"), false, "[codein \"go\"] closes because ] terminates");
    checkParity(global.isInsideCodeBlock("[codein \"go\" ]"), false, "[codein \"go\" ] closes because ] terminates");
    checkParity(global.isInsideCodeBlock("[codein \"g\\]"), false, "Still in codein arg");

    checkParity(global.escapeCodeBlockContent("text \\] text"), "text \\] text", "preserves escaped \\]");
    checkParity(global.escapeCodeBlockContent("text \\\\\] text"), "text \\\\\\] text", "escapes double escaped \\\\\]");

    checkParity(global.isInsideCodeBlock("[code["), true, "[code[ leaves it open with caret after [ inside code content");
    checkParity(global.isInsideCodeBlock("[code[]"), false, "[code[] is closed by the final ]");
    checkParity(global.isInsideCodeBlock("[codein["), true, "[codein[ leaves it open with caret after [ inside code content after empty arg");
    checkParity(global.isInsideCodeBlock("[codein[]"), false, "[codein[] is closed by the final ]");
    console.log("PASS: All parity tests passed");

    // 1. Text pasted outside a code block is not rewritten
    let mockTextareaOutside = {
        value: "regular text ",
        selectionStart: 13,
        selectionEnd: 13,
        readOnly: false,
        disabled: false,
        setRangeText: function(replacement, start, end, selectionMode) {
            this.value = this.value.substring(0, start) + replacement + this.value.substring(end);
            this.selectionStart = start + replacement.length;
            this.selectionEnd = start + replacement.length;
        },
        dispatchEvent: function(e) {}
    };
    let preventedOutside = false;
    let mockEventOutside = {
        target: mockTextareaOutside,
        clipboardData: {
            getData: (type) => "hello ] world"
        },
        preventDefault: () => { preventedOutside = true; }
    };
    let handledOutside = global.handleTextPaste(mockEventOutside);
    if (handledOutside) {
        throw new Error("FAIL: Text paste outside code block should not be handled by handleTextPaste");
    }
    if (preventedOutside) {
        throw new Error("FAIL: preventDefault should not be called outside code block");
    }
    if (mockTextareaOutside.value !== "regular text ") {
        throw new Error("FAIL: textarea value should remain unchanged outside code block");
    }
    console.log("PASS: Text paste outside code block not handled and unmodified");

    // 2. Non-empty textarea selection inside a code block is replaced correctly
    let mockTextareaSelection = {
        value: "[code \nreplace me\n]",
        selectionStart: 7,
        selectionEnd: 17,
        readOnly: false,
        disabled: false,
        setRangeText: function(replacement, start, end, selectionMode) {
            this.value = this.value.substring(0, start) + replacement + this.value.substring(end);
            if (selectionMode === 'end') {
                this.selectionStart = start + replacement.length;
                this.selectionEnd = start + replacement.length;
            }
        },
        dispatchEvent: function(e) {}
    };
    let mockEventSelection = {
        target: mockTextareaSelection,
        clipboardData: {
            getData: (type) => "new ] content"
        },
        preventDefault: () => {}
    };
    global.handleTextPaste(mockEventSelection);
    if (mockTextareaSelection.value !== "[code \nnew \\] content\n]") {
        throw new Error("FAIL: Non-empty selection replacement failed. Got: " + mockTextareaSelection.value);
    }
    console.log("PASS: Non-empty selection replaced correctly inside code block");

    // 3. Existing URL paste path outside code blocks still works
    let mockTextareaUrl = {
        value: "check this out: ",
        selectionStart: 16,
        selectionEnd: 16,
        readOnly: false,
        disabled: false,
        setRangeText: function(replacement, start, end, selectionMode) {
            this.value = this.value.substring(0, start) + replacement + this.value.substring(end);
            this.selectionStart = start + replacement.length;
            this.selectionEnd = start + replacement.length;
        },
        dispatchEvent: function(e) {}
    };
    let preventedUrl = false;
    let mockEventUrl = {
        target: mockTextareaUrl,
        clipboardData: {
            getData: (type) => "https://example.com"
        },
        preventDefault: () => { preventedUrl = true; }
    };
    mockEventUrl.clipboardData.items = []; // Need to mock handlePaste flow which checks items for image
    global.handlePaste(mockEventUrl);
    if (!preventedUrl) {
        throw new Error("FAIL: preventDefault was not called for URL paste outside code block");
    }
    if (!mockTextareaUrl.value.includes("[link https://example.com]")) {
        throw new Error("FAIL: URL paste outside code block failed. Got: " + mockTextareaUrl.value);
    }
    console.log("PASS: URL paste outside code block works");

    // Restore globals
    global.document = _originalDoc;
    global.window = _originalWin;
}

// Live-events HTMX-style fragment swap & XSS safety tests
(async function testLiveEvents() {
    const assert = require('assert');
    const liveEvents = require('../../core/templates/assets/live-events.js');

    // 1. Safe fragment URL validation (rejects cross-origin / protocol-relative / javascript: URLs)
    assert.strictEqual(liveEvents.isSafeFragmentURL('/usr/notifications/fragment/list'), true);
    assert.strictEqual(liveEvents.isSafeFragmentURL('//evil.example/frag'), false);
    assert.strictEqual(liveEvents.isSafeFragmentURL('https://evil.example/frag'), false);
    assert.strictEqual(liveEvents.isSafeFragmentURL('javascript:alert(1)'), false);

    // 2. Event kind extraction preserves canonical envelope neutrality without legacy fallbacks
    assert.strictEqual(liveEvents.parseEventKind(JSON.stringify({ kind: 'notification', data: { notification: { id: 1 } } })), 'notification');
    assert.strictEqual(liveEvents.parseEventKind(JSON.stringify({ kind: 'task', data: { notification: { id: 1 } } })), 'task');
    assert.strictEqual(liveEvents.parseEventKind(JSON.stringify({ data: { notification: { id: 1 } } })), null);
    assert.strictEqual(liveEvents.parseEventKind(JSON.stringify({ kind: 'task', data: {} })), 'task');

    // 3. Declarative DOM target matching & server-rendered fragment swap (innerHTML & outerHTML)
    let listInnerHTML = '<div id="notifications-empty">No notifications</div>';
    let countOuterHTML = '<a id="notif-index">Notifications</a>';
    const listEl = {
        getAttribute: (k) => ({
            'data-live-event': 'notification',
            'data-live-url': '/usr/notifications/fragment/list',
            'data-live-swap': 'innerHTML'
        })[k],
        set innerHTML(v) { listInnerHTML = v; },
        get innerHTML() { return listInnerHTML; }
    };
    const countEl = {
        getAttribute: (k) => ({
            'data-live-event': 'notification',
            'data-live-url': '/usr/notifications/fragment/count',
            'data-live-swap': 'outerHTML'
        })[k],
        replaceWith: (node) => { countOuterHTML = node.html; },
        set outerHTML(v) { countOuterHTML = v; }
    };
    const mockDoc = {
        querySelectorAll: (sel) => sel === '[data-live-event][data-live-url]' ? [listEl, countEl] : [],
        createElement: (tag) => {
            if (tag === 'template') {
                return {
                    _html: '',
                    set innerHTML(v) { this._html = v; },
                    get content() { return { firstElementChild: { html: this._html } }; }
                };
            }
            return {};
        }
    };

    const fetched = [];
    const mockFetch = async (url, opts) => {
        fetched.push({ url, opts });
        if (url === '/usr/notifications/fragment/list') {
            return {
                ok: true,
                redirected: false,
                headers: { get: () => 'text/html; charset=utf-8' },
                text: async () => '<div class="notification" id="notif-9">&lt;script&gt;alert(1)&lt;/script&gt;</div>'
            };
        }
        return {
            ok: true,
            redirected: false,
            headers: { get: () => 'text/html; charset=utf-8' },
            text: async () => '<a href="/usr/notifications" id="notif-index">Notifications (1)</a>'
        };
    };

    const updated = await liveEvents.handleMessage(
        JSON.stringify({ kind: 'notification', data: { notification: { id: 9, message: '<script>alert(1)</script>', link: 'javascript:alert(1)' } } }),
        mockDoc,
        mockFetch
    );
    assert.strictEqual(updated, 2);
    assert.strictEqual(fetched[0].opts.credentials, 'same-origin');
    assert.strictEqual(fetched[0].opts.headers['X-Live-Fragment'], '1');
    assert(listInnerHTML.includes('&lt;script&gt;alert(1)&lt;/script&gt;'));
    assert(!listInnerHTML.includes('<script>'));
    assert(countOuterHTML.includes('Notifications (1)'));

    // 4. Rejects redirected or non-HTML responses (e.g. session expired -> login redirect)
    const redirectedUpdated = await liveEvents.refreshTarget(listEl, async () => ({
        ok: true,
        redirected: true,
        headers: { get: () => 'text/html' },
        text: async () => '<form>Login</form>'
    }));
    assert.strictEqual(redirectedUpdated, false);

    // 5. Reconnect reconciles all targets from authoritative HTTP endpoints
    const reconciled = await liveEvents.refreshAllTargets(mockDoc, mockFetch);
    assert.strictEqual(reconciled, 2);

    // An older response can arrive after a newer invalidation has completed.
    let deliverOlder;
    const older = liveEvents.refreshTarget(listEl, () => new Promise(resolve => {
        deliverOlder = resolve;
    }), mockDoc);
    assert.strictEqual(await liveEvents.refreshTarget(listEl, mockFetch, mockDoc), true);
    deliverOlder({
        ok: true,
        redirected: false,
        headers: { get: () => 'text/html' },
        text: async () => '<div>Older inbox snapshot</div>'
    });
    assert.strictEqual(await older, false);
    assert(!listInnerHTML.includes('Older inbox snapshot'));

    // 6. Verify live-events.js does not concatenate n.message/n.link into innerHTML and legacy compatibility is absent
    const liveJS = fs.readFileSync(path.join(__dirname, '../../core/templates/assets/live-events.js'), 'utf8');
    assert(!liveJS.includes('n.message'), 'live-events.js must not render n.message');
    assert(!liveJS.includes('n.link'), 'live-events.js must not render n.link');
    assert(!liveJS.includes('data.notification'), 'live-events.js must not parse legacy notification payloads');
    assert(!fs.existsSync(path.join(__dirname, '../../core/templates/assets/notifications.js')), 'legacy notifications.js should be removed');

    console.log('PASS: Live-events HTMX fragment swap and XSS safety tests');
})().catch(err => {
    console.error(err);
    process.exit(1);
});

// Run the asset as a classic script so currentScript reflects the template's flag.
{
    const vm = require('node:vm');
    function loadSite(revalidate) {
        const listeners = new Map();
        let reloads = 0;
        vm.runInNewContext(siteJsContent, {
            document: {
                addEventListener() {},
                currentScript: { hasAttribute: (name) => revalidate && name === 'data-revalidate-on-restore' },
            },
            window: {
                addEventListener: (event, listener) => listeners.set(event, listener),
                location: { reload: () => reloads++ },
            },
        });
        return {listeners, countReloads: () => reloads};
    }
    const {listeners, countReloads} = loadSite(true);
    const show = listeners.get('pageshow');
    assert(typeof show === 'function', 'sensitive page uses the restoration listener');
    show({persisted: false});
    assert(countReloads() === 0, 'initial page load does not reload');
    show({persisted: true});
    assert(countReloads() === 1, 'persisted page restoration reloads once');
    assert(!loadSite(false).listeners.has('pageshow'), 'public pages retain their normal restoration behavior');
}
