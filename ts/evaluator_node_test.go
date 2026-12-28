package ts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// evaluatorHarness loads the embedded reactive core into Node with the few
// helpers it expects from the runtime wrapper, then runs the checks below.
const evaluatorHarness = `'use strict';
var root = globalThis;
root.Node = root.Node || function Node() {};
var P = '';
var api = {};
function qsa() { return []; }
function bound() { return false; }
function applyDirectives() {}
%CORE%
var failures = [];
function check(name, got, want) {
  if (JSON.stringify(got) !== JSON.stringify(want)) {
    failures.push(name + ': got ' + JSON.stringify(got) + ', want ' + JSON.stringify(want));
  }
}

var s = { n: 1, obj: { c: 5 }, list: [1, 2] };
check('postfix ++ returns old', evalExpr('n++', s), 1);
check('postfix ++ updates', s.n, 2);
check('postfix -- returns old', evalExpr('n--', s), 2);
check('postfix -- updates', s.n, 1);
check('prefix ++', evalExpr('++n', s), 2);
check('prefix --', evalExpr('--n', s), 1);
check('+= number', evalExpr('n += 4', s), 5);
check('-= number', evalExpr('n -= 2', s), 3);
check('+= string', evalExpr("label = 'a'; label += 'b'", s), 'ab');
check('member ++', (evalExpr('obj.c++', s), s.obj.c), 6);
check('member +=', evalExpr('obj.c += 10', s), 16);
check('index -=', (evalExpr('list[1] -= 2', s), s.list[1]), 0);
check('prefix in expression', evalExpr('m = 1; k = 10 - --m; k', s), 10);
check('statements', evalExpr('n = 0; n++; n++; n += 3; n', s), 5);
check('comparison still works', evalExpr('n == 5 && n <= 5 && n != 4', s), true);
check('assignment still works', evalExpr('obj.c = 1; obj.c', s), 1);
check('unary minus', evalExpr('-n', s), -5);
check('double negation with space', evalExpr('- -n', s), 5);
evalExpr('__proto__ = 1; constructor += 1; obj.__proto__ = 2', s);
check('blocked keys untouched', Object.getPrototypeOf(s.obj) === Object.prototype && typeof s.constructor, 'function');

var scope = reactive({ a: 1 });
var seen = [];
createEffect(function () { seen.push(evalExpr('fresh', scope)); });
evalExpr('fresh = 7', scope);
Promise.resolve().then(function () {
  check('new key is reactive', seen, [undefined, 7]);
  evalExpr('fresh++', scope);
  return Promise.resolve();
}).then(function () {
  check('new key ++ is reactive', seen, [undefined, 7, 8]);
  var nested = reactive({ user: { name: 'a' } });
  var names = [];
  createEffect(function () { names.push(evalExpr('user.name', nested)); });
  evalExpr("user.name = 'b'", nested);
  return Promise.resolve().then(function () {
    check('nested assignment is reactive', names, ['a', 'b']);
  });
}).then(function () {
  if (failures.length) {
    console.error(failures.join('\n'));
    process.exit(1);
  }
  console.log('ok');
});
`

func TestEvaluator_Node(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	src := strings.Replace(evaluatorHarness, "%CORE%", reactiveCoreTS, 1)
	path := filepath.Join(t.TempDir(), "evaluator.js")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(node, path).CombinedOutput()
	if err != nil {
		t.Fatalf("node evaluator checks failed: %v\n%s", err, out)
	}
}
