#ifndef _XOPEN_SOURCE
#define _XOPEN_SOURCE 700
#endif
#include <inttypes.h>
#include <stddef.h>
#include <stdint.h>
#include <float.h>
#include <signal.h>
#ifdef _WIN32
#include <fcntl.h>
#include <io.h>
#endif
#if defined(__FAST_MATH__) || FLT_EVAL_METHOD < 0 || FLT_EVAL_METHOD == 1 || FLT_EVAL_METHOD == 2
#error "Due needs strict binary64 arithmetic"
#endif

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#if defined(__unix__) || defined(__APPLE__)
#include <sys/resource.h>
#endif

#if !defined(__GNUC__)
#error "Due needs gcc or clang"
#endif
#pragma GCC diagnostic ignored "-Wunused-function"
#pragma GCC diagnostic ignored "-Wunused-variable"

/* ---- values ---- */

typedef struct Obj Obj;
typedef struct {
  uint32_t h;
  union { int64_t i; double f; Obj *o; } u;
} V;
typedef V (*Code)(V self, V *a);

enum { H_IMM, H_PTR, H_TAIL };
enum { K_STR, K_BOX };
enum { E_LIST, E_INT, E_FLOAT, E_STR, E_SYM };

struct Obj {
  union { size_t rc; Obj *next; } m; /* next is used only while freeing */
  uint32_t kind, tag;
  size_t n; /* fields, or bytes of a string */
  Code code;
  V f[];
};

static const V due_unit = {H_IMM, {0}};
static const V due_tail = {H_TAIL, {0}};
static struct { Code code; V self; V a[DUE_MAX_ARGS]; } due_tc;
static size_t due_live;
static uintptr_t due_limit;

_Noreturn static void due_trap(const char *why) {
  fflush(stdout);
  fprintf(stderr, "trap: %s\n", why);
  exit(1);
}
_Noreturn static void due_unreachable(void) { due_trap("internal error: no branch matched"); }

static inline void due_stack(void) {
  if ((uintptr_t)__builtin_frame_address(0) < due_limit) due_trap("resource-exhaustion");
}

static inline V due_int(int64_t i) { V v; v.h = H_IMM; v.u.i = i; return v; }
static inline V due_float(double f) { V v; v.h = H_IMM; v.u.f = f; return v; }
static inline V due_ptr(Obj *o) { V v; v.h = H_PTR; v.u.o = o; return v; }
static inline V due_bool(int b) { return due_int(b != 0); }
static inline int64_t due_tag(V v) { return v.h == H_PTR ? (int64_t)v.u.o->tag : v.u.i; }
static inline char *due_bytes(V v) { return (char *)v.u.o->f; }

static Obj *due_alloc(uint32_t kind, uint32_t tag, size_t n, size_t unit) {
  if (n > (SIZE_MAX - sizeof(Obj)) / unit) due_trap("resource-exhaustion");
  Obj *o = malloc(sizeof(Obj) + n * unit);
  if (!o) due_trap("resource-exhaustion");
  o->m.rc = 1; o->kind = kind; o->tag = tag; o->n = n; o->code = NULL;
  due_live++;
  return o;
}

static inline V due_dup(V v) { if (v.h == H_PTR) v.u.o->m.rc++; return v; }

/* Iterative, so that releasing a long list needs no stack. */
static void due_free(Obj *o) {
  o->m.next = NULL;
  while (o) {
    Obj *c = o;
    o = c->m.next;
    if (c->kind == K_BOX)
      for (size_t i = 0; i < c->n; i++) {
        V v = c->f[i];
        if (v.h == H_PTR && --v.u.o->m.rc == 0) { v.u.o->m.next = o; o = v.u.o; }
      }
    free(c);
    due_live--;
  }
}
static inline void due_rel(V v) { if (v.h == H_PTR && --v.u.o->m.rc == 0) due_free(v.u.o); }

/* ---- calls: the callee owns self and its arguments ---- */

static inline V due_run(V r) {
  for (;;) {
    if (r.h != H_TAIL) return r;
    r = due_tc.code(due_tc.self, due_tc.a);
  }
}
static V due_call(V f, V *a) { return due_run(f.u.o->code(due_dup(f), a)); } /* borrows f */

/* ---- construction ---- */

static V due_box(uint32_t tag, size_t n, const V *a) {
  Obj *o = due_alloc(K_BOX, tag, n, sizeof(V));
  for (size_t i = 0; i < n; i++) o->f[i] = a[i];
  return due_ptr(o);
}
static V due_closure(Code code, size_t n, const V *a) {
  V v = due_box(0, n, a);
  v.u.o->code = code;
  return v;
}
static V due_str(const char *s, size_t n) {
  Obj *o = due_alloc(K_STR, 0, n, 1);
  if (n) memcpy(o->f, s, n);
  return due_ptr(o);
}
static V due_cstr(const char *s) { return due_str(s, strlen(s)); }
static V due_cons(V h, V t) { return due_box(1, 2, (V[]){h, t}); }
static V due_some(V v) { return due_box(1, 1, &v); }
static V due_list(size_t n, const V *a) {
  V r = due_unit;
  while (n) r = due_cons(a[--n], r);
  return r;
}
static V due_field(V r, size_t i) {
  V v = due_dup(r.u.o->f[i]);
  due_rel(r);
  return v;
}
static V due_update(V r, size_t n, const int *idx, const V *a) {
  if (r.u.o->m.rc != 1) {
    V c = due_box(r.u.o->tag, r.u.o->n, r.u.o->f);
    for (size_t i = 0; i < c.u.o->n; i++) due_dup(c.u.o->f[i]);
    due_rel(r);
    r = c;
  }
  for (size_t i = 0; i < n; i++) {
    V old = r.u.o->f[idx[i]];
    r.u.o->f[idx[i]] = a[i];
    due_rel(old);
  }
  return r;
}

/* ---- numbers ---- */

static inline V due_add(V a, V b) {
  int64_t r;
  if (__builtin_add_overflow(a.u.i, b.u.i, &r)) due_trap("integer-overflow");
  return due_int(r);
}
static inline V due_sub(V a, V b) {
  int64_t r;
  if (__builtin_sub_overflow(a.u.i, b.u.i, &r)) due_trap("integer-overflow");
  return due_int(r);
}
static inline V due_mul(V a, V b) {
  int64_t r;
  if (__builtin_mul_overflow(a.u.i, b.u.i, &r)) due_trap("integer-overflow");
  return due_int(r);
}
static inline V due_div(V a, V b) {
  if (b.u.i == 0) due_trap("division-by-zero");
  if (a.u.i == INT64_MIN && b.u.i == -1) due_trap("integer-overflow");
  return due_int(a.u.i / b.u.i);
}
static inline V due_rem(V a, V b) {
  if (b.u.i == 0) due_trap("division-by-zero");
  return due_int(b.u.i == -1 ? 0 : a.u.i % b.u.i);
}
#define DUE_CMP(name, field, op) \
  static inline V name(V a, V b) { return due_bool(a.u.field op b.u.field); }
DUE_CMP(due_eq, i, ==) DUE_CMP(due_ne, i, !=) DUE_CMP(due_lt, i, <)
DUE_CMP(due_le, i, <=) DUE_CMP(due_gt, i, >) DUE_CMP(due_ge, i, >=)
DUE_CMP(due_feq, f, ==) DUE_CMP(due_fne, f, !=) DUE_CMP(due_flt, f, <)
DUE_CMP(due_fle, f, <=) DUE_CMP(due_fgt, f, >) DUE_CMP(due_fge, f, >=)
DUE_CMP(due_and, i, &) DUE_CMP(due_or, i, |)
static inline V due_not(V a) { return due_bool(!a.u.i); }
static inline V due_fadd(V a, V b) { return due_float(a.u.f + b.u.f); }
static inline V due_fsub(V a, V b) { return due_float(a.u.f - b.u.f); }
static inline V due_fmul(V a, V b) { return due_float(a.u.f * b.u.f); }
__attribute__((no_sanitize("float-divide-by-zero")))
static V due_fdiv(V a, V b) { return due_float(a.u.f / b.u.f); }
static inline V due_int_to_float(V a) { return due_float((double)a.u.i); }
static V due_float_to_int(V a) {
  if (!(a.u.f >= -9223372036854775808.0 && a.u.f < 9223372036854775808.0))
    due_trap("float-conversion");
  return due_int((int64_t)a.u.f);
}
static int due_fsame(double a, double b) { return memcmp(&a, &b, sizeof a) == 0; }

/* Writes d with p+1 digits; reports whether the text identifies d. */
static int due_digits(double d, int p, char b[40]) {
  snprintf(b, 40, "%.*e", p, d);
  if (strtod(b, NULL) == d) return 1;
  /* At a power of two the gap above is wider than the gap below, so the
     next decimal up may identify d although the nearest one does not. */
  char *s = strchr(b, 'e');
  while (s > b) {
    s--;
    if (*s == '.' || *s == '-') continue;
    if (*s != '9') { ++*s; return strtod(b, NULL) == d; }
    *s = '0';
  }
  return 0;
}

static void due_ftext(double d, char out[64]) {
  if (d != d) { strcpy(out, "nan"); return; }
  if (d - d != 0) { strcpy(out, d > 0 ? "inf" : "-inf"); return; }
  char b[40], dig[24];
  for (int p = 0; p < 17; p++) {
    if (due_digits(d, p, b)) break;
  }
  int n = 0, e;
  char *s = b, *o = out;
  if (*s == '-') { *o++ = '-'; s++; }
  for (; *s != 'e'; s++) if (*s >= '0' && *s <= '9') dig[n++] = *s;
  e = atoi(s + 1);
  if (e < -5 || e >= 16) {
    *o++ = dig[0]; *o++ = '.';
    if (n == 1) *o++ = '0';
    for (int i = 1; i < n; i++) *o++ = dig[i];
    snprintf(o, 8, "e%+d", e);
    return;
  }
  if (e < 0) {
    *o++ = '0'; *o++ = '.';
    for (int i = -1; i > e; i--) *o++ = '0';
    for (int i = 0; i < n; i++) *o++ = dig[i];
  } else {
    for (int i = 0; i <= e; i++) *o++ = i < n ? dig[i] : '0';
    *o++ = '.';
    if (n <= e + 1) *o++ = '0';
    for (int i = e + 1; i < n; i++) *o++ = dig[i];
  }
  *o = 0;
}
static V due_int_to_string(V a) {
  char b[32];
  snprintf(b, sizeof b, "%" PRId64, a.u.i);
  return due_cstr(b);
}
static V due_float_to_string(V a) {
  char b[64];
  due_ftext(a.u.f, b);
  return due_cstr(b);
}

/* ---- strings and input/output ---- */

static int due_scmp(V a, V b) {
  size_t x = a.u.o->n, y = b.u.o->n;
  int c = memcmp(due_bytes(a), due_bytes(b), x < y ? x : y);
  return c ? c : (x > y) - (x < y);
}
static int due_same(V a, V b) { return a.u.o->n == b.u.o->n && due_scmp(a, b) == 0; }
static V due_str_eq(V a, V b) {
  V r = due_bool(due_same(a, b));
  due_rel(a); due_rel(b);
  return r;
}
static V due_concat(V a, V b) {
  size_t x = a.u.o->n, y = b.u.o->n;
  if (x > SIZE_MAX - y) due_trap("resource-exhaustion");
  V r = due_ptr(due_alloc(K_STR, 0, x + y, 1));
  memcpy(due_bytes(r), due_bytes(a), x);
  memcpy(due_bytes(r) + x, due_bytes(b), y);
  due_rel(a); due_rel(b);
  return r;
}

typedef struct { char *p; size_t n, cap; } Buf;
static void due_put(Buf *b, const char *s, size_t n) {
  if (n > b->cap - b->n) {
    if (n > SIZE_MAX / 2 - b->n) due_trap("resource-exhaustion");
    size_t cap = (b->n + n) * 2;
    char *p = realloc(b->p, cap);
    if (!p) due_trap("resource-exhaustion");
    b->p = p; b->cap = cap;
  }
  memcpy(b->p + b->n, s, n);
  b->n += n;
}
static V due_buf_str(Buf *b) {
  V r = due_str(b->p, b->n);
  free(b->p);
  return r;
}

static V due_print(V s) {
  size_t n = s.u.o->n;
  if (n && fwrite(due_bytes(s), 1, n, stdout) != n) due_trap("io-failure");
  due_rel(s);
  return due_unit;
}

static int due_utf8(const char *p, size_t n) {
  const unsigned char *s = (const unsigned char *)p;
  for (size_t i = 0; i < n;) {
    unsigned c = s[i++], k, lo = 0x80, hi = 0xBF;
    if (c < 0x80) continue;
    if (c >= 0xC2 && c <= 0xDF) k = 1;
    else if (c >= 0xE0 && c <= 0xEF) {
      k = 2;
      if (c == 0xE0) lo = 0xA0;
      if (c == 0xED) hi = 0x9F;
    } else if (c >= 0xF0 && c <= 0xF4) {
      k = 3;
      if (c == 0xF0) lo = 0x90;
      if (c == 0xF4) hi = 0x8F;
    } else return 0;
    for (; k; k--, i++, lo = 0x80, hi = 0xBF)
      if (i >= n || s[i] < lo || s[i] > hi) return 0;
  }
  return 1;
}

static int due_eof;
static V due_read_line(void) {
  Buf b = {0};
  int c;
  if (fflush(stdout)) due_trap("io-failure");
  if (due_eof) return due_unit;
  while ((c = getc(stdin)) != EOF && c != '\n') {
    char ch = (char)c;
    due_put(&b, &ch, 1);
  }
  if (c == EOF) {
    if (ferror(stdin)) due_trap("io-failure");
    due_eof = 1;
    if (b.n == 0) return due_unit;
  }
  if (!due_utf8(b.p, b.n)) due_trap("io-failure");
  return due_some(due_buf_str(&b));
}

/* ---- lists ---- */

static V due_map(V xs, V f) {
  V head = due_unit, *end = &head;
  for (V p = xs; p.h == H_PTR; p = p.u.o->f[1]) {
    V c = due_cons(due_call(f, (V[]){due_dup(p.u.o->f[0])}), due_unit);
    *end = c;
    end = &c.u.o->f[1];
  }
  due_rel(xs); due_rel(f);
  return head;
}
static V due_filter(V xs, V f) {
  V head = due_unit, *end = &head;
  for (V p = xs; p.h == H_PTR; p = p.u.o->f[1])
    if (due_call(f, (V[]){due_dup(p.u.o->f[0])}).u.i) {
      V c = due_cons(due_dup(p.u.o->f[0]), due_unit);
      *end = c;
      end = &c.u.o->f[1];
    }
  due_rel(xs); due_rel(f);
  return head;
}
static V due_fold(V xs, V acc, V f) {
  for (V p = xs; p.h == H_PTR; p = p.u.o->f[1])
    acc = due_call(f, (V[]){acc, due_dup(p.u.o->f[0])});
  due_rel(xs); due_rel(f);
  return acc;
}
static V due_each(V xs, V f) {
  for (V p = xs; p.h == H_PTR; p = p.u.o->f[1])
    due_rel(due_call(f, (V[]){due_dup(p.u.o->f[0])}));
  due_rel(xs); due_rel(f);
  return due_unit;
}

/* ---- dictionaries: persistent AVL trees; the tag is the height ---- */

#define DK(t) ((t).u.o->f[0])
#define DV(t) ((t).u.o->f[1])
#define DL(t) ((t).u.o->f[2])
#define DR(t) ((t).u.o->f[3])
static uint32_t d_h(V t) { return t.h == H_PTR ? t.u.o->tag : 0; }
static int d_cmp(V a, V b) {
  return a.h == H_PTR ? due_scmp(a, b) : (a.u.i > b.u.i) - (a.u.i < b.u.i);
}
static V d_node(V k, V v, V l, V r) {
  uint32_t a = d_h(l), b = d_h(r);
  return due_box((a > b ? a : b) + 1, 4, (V[]){k, v, l, r});
}
static V d_bal(V k, V v, V l, V r) { /* owns everything */
  V t;
  if (d_h(l) > d_h(r) + 1) {
    V m = DR(l);
    if (d_h(DL(l)) >= d_h(m))
      t = d_node(due_dup(DK(l)), due_dup(DV(l)), due_dup(DL(l)), d_node(k, v, due_dup(m), r));
    else
      t = d_node(due_dup(DK(m)), due_dup(DV(m)),
                 d_node(due_dup(DK(l)), due_dup(DV(l)), due_dup(DL(l)), due_dup(DL(m))),
                 d_node(k, v, due_dup(DR(m)), r));
    due_rel(l);
    return t;
  }
  if (d_h(r) > d_h(l) + 1) {
    V m = DL(r);
    if (d_h(DR(r)) >= d_h(m))
      t = d_node(due_dup(DK(r)), due_dup(DV(r)), d_node(k, v, l, due_dup(m)), due_dup(DR(r)));
    else
      t = d_node(due_dup(DK(m)), due_dup(DV(m)), d_node(k, v, l, due_dup(DL(m))),
                 d_node(due_dup(DK(r)), due_dup(DV(r)), due_dup(DR(m)), due_dup(DR(r))));
    due_rel(r);
    return t;
  }
  return d_node(k, v, l, r);
}
static V d_ins(V t, V k, V v) { /* borrows everything */
  if (t.h != H_PTR) return d_node(due_dup(k), due_dup(v), due_unit, due_unit);
  int c = d_cmp(k, DK(t));
  if (c == 0) return d_node(due_dup(k), due_dup(v), due_dup(DL(t)), due_dup(DR(t)));
  if (c < 0) return d_bal(due_dup(DK(t)), due_dup(DV(t)), d_ins(DL(t), k, v), due_dup(DR(t)));
  return d_bal(due_dup(DK(t)), due_dup(DV(t)), due_dup(DL(t)), d_ins(DR(t), k, v));
}
static V d_del(V t, V k) { /* borrows everything */
  if (t.h != H_PTR) return due_unit;
  int c = d_cmp(k, DK(t));
  if (c < 0) return d_bal(due_dup(DK(t)), due_dup(DV(t)), d_del(DL(t), k), due_dup(DR(t)));
  if (c > 0) return d_bal(due_dup(DK(t)), due_dup(DV(t)), due_dup(DL(t)), d_del(DR(t), k));
  if (DL(t).h != H_PTR) return due_dup(DR(t));
  if (DR(t).h != H_PTR) return due_dup(DL(t));
  V m = DR(t);
  while (DL(m).h == H_PTR) m = DL(m);
  return d_bal(due_dup(DK(m)), due_dup(DV(m)), due_dup(DL(t)), d_del(DR(t), DK(m)));
}
static V due_dict_put(V t, V k, V v) {
  V r = d_ins(t, k, v);
  due_rel(t); due_rel(k); due_rel(v);
  return r;
}
static V due_dict_remove(V t, V k) {
  V r = d_del(t, k);
  due_rel(t); due_rel(k);
  return r;
}
static V due_dict_get(V t, V k) {
  V p = t, r = due_unit;
  while (p.h == H_PTR) {
    int c = d_cmp(k, DK(p));
    if (c == 0) { r = due_some(due_dup(DV(p))); break; }
    p = c < 0 ? DL(p) : DR(p);
  }
  due_rel(t); due_rel(k);
  return r;
}
static V due_dict(size_t n, const V *a) {
  V t = due_unit;
  for (size_t i = 0; i < n; i++) t = due_dict_put(t, a[2 * i], a[2 * i + 1]);
  return t;
}
static V d_list(V t, V acc) {
  if (t.h != H_PTR) return acc;
  acc = d_list(DR(t), acc);
  acc = due_cons(due_box(0, 2, (V[]){due_dup(DK(t)), due_dup(DV(t))}), acc);
  return d_list(DL(t), acc);
}
static V due_dict_to_list(V t) {
  V r = d_list(t, due_unit);
  due_rel(t);
  return r;
}
static V due_list_to_dict(V xs) {
  V t = due_unit;
  for (V p = xs; p.h == H_PTR; p = p.u.o->f[1]) {
    V e = p.u.o->f[0];
    t = due_dict_put(t, due_dup(e.u.o->f[0]), due_dup(e.u.o->f[1]));
  }
  due_rel(xs);
  return t;
}

/* ---- code as data ---- */

static V due_atom(uint32_t tag, V v) { return due_box(tag, 1, &v); }
static V due_elift_int(V v) { return due_atom(E_INT, v); }
static V due_elift_string(V v) { return due_atom(E_STR, v); }
static V due_elift_float(V v) {
  if (v.u.f - v.u.f != 0) due_trap("non-finite-literal");
  return due_atom(E_FLOAT, v);
}
static V due_elift_bool(V v) { return due_atom(E_SYM, due_cstr(v.u.i ? "true" : "false")); }
static V due_elift_unit(V v) { (void)v; return due_atom(E_SYM, due_cstr("unit")); }

static V due_elist(size_t n, const V *a, const int *splice) {
  size_t total = 0, k = 0;
  for (size_t i = 0; i < n; i++) {
    if (!splice[i]) { total++; continue; }
    for (V p = a[i]; p.h == H_PTR; p = p.u.o->f[1]) total++;
  }
  if (total == 0) due_trap("empty-splice");
  Obj *o = due_alloc(K_BOX, E_LIST, total, sizeof(V));
  for (size_t i = 0; i < n; i++) {
    if (!splice[i]) { o->f[k++] = a[i]; continue; }
    for (V p = a[i]; p.h == H_PTR; p = p.u.o->f[1]) o->f[k++] = due_dup(p.u.o->f[0]);
    due_rel(a[i]);
  }
  return due_ptr(o);
}
static V due_slice(V e, size_t before, size_t after) { /* borrows e */
  V r = due_unit;
  for (size_t i = e.u.o->n - after; i > before; i--) r = due_cons(due_dup(e.u.o->f[i - 1]), r);
  return r;
}
static void due_eprint(Buf *b, V e) {
  due_stack();
  V x = e.u.o->f[0];
  char t[64];
  switch (e.u.o->tag) {
  case E_LIST:
    due_put(b, "[", 1);
    for (size_t i = 0; i < e.u.o->n; i++) {
      if (i) due_put(b, " ", 1);
      due_eprint(b, e.u.o->f[i]);
    }
    due_put(b, "]", 1);
    break;
  case E_INT:
    snprintf(t, sizeof t, "%" PRId64, x.u.i);
    due_put(b, t, strlen(t));
    break;
  case E_FLOAT:
    due_ftext(x.u.f, t);
    due_put(b, t, strlen(t));
    break;
  case E_SYM:
    due_put(b, due_bytes(x), x.u.o->n);
    break;
  case E_STR:
    due_put(b, "\"", 1);
    for (size_t i = 0; i < x.u.o->n; i++) {
      char c = due_bytes(x)[i];
      switch (c) {
      case '\n': due_put(b, "\\n", 2); break;
      case '\t': due_put(b, "\\t", 2); break;
      case '"': due_put(b, "\\\"", 2); break;
      case '\\': due_put(b, "\\\\", 2); break;
      default: due_put(b, &c, 1);
      }
    }
    due_put(b, "\"", 1);
    break;
  }
}
static V due_expr_to_string(V e) {
  Buf b = {0};
  due_eprint(&b, e);
  due_rel(e);
  return due_buf_str(&b);
}
static V due_literal(V e, uint32_t tag) {
  V r = e.u.o->tag == tag ? due_some(due_dup(e.u.o->f[0])) : due_unit;
  due_rel(e);
  return r;
}
static V due_int_literal(V e) { return due_literal(e, E_INT); }
static V due_float_literal(V e) { return due_literal(e, E_FLOAT); }
static V due_string_literal(V e) { return due_literal(e, E_STR); }

/* ---- start and finish ---- */

static void due_start(void) {
#ifdef SIGPIPE
  signal(SIGPIPE, SIG_IGN); /* a closed pipe becomes an io-failure trap */
#endif
#ifdef _WIN32
  _setmode(_fileno(stdin), _O_BINARY);
  _setmode(_fileno(stdout), _O_BINARY);
#endif
  size_t size = (size_t)1 << 20, margin = (size_t)256 << 10;
#if defined(__unix__) || defined(__APPLE__)
  struct rlimit r;
  if (getrlimit(RLIMIT_STACK, &r) == 0) {
    size_t cap = (size_t)64 << 20;
    size = r.rlim_cur == RLIM_INFINITY || r.rlim_cur > cap ? cap : (size_t)r.rlim_cur;
  }
#endif
  uintptr_t here = (uintptr_t)__builtin_frame_address(0);
  size_t room = size > 2 * margin ? size - margin : size / 2;
  due_limit = here > room ? here - room : 0;
}
static int due_finish(void) {
  if (fflush(stdout)) due_trap("io-failure");
#ifdef DUE_CHECK_LEAKS
  if (due_live) {
    fprintf(stderr, "due: %zu objects were not released\n", due_live);
    return 3;
  }
#endif
  return 0;
}
