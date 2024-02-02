import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:highlight/highlight.dart';

import 'package:highlight/src/mode.dart';
import 'package:highlight/src/common_modes.dart';

double getIconSize() {
  return 20;
}


// GENERATED CODE - DO NOT MODIFY BY HAND

//import 'package:flutter_code_editor/src/mode.dart';
//import '../src/common_modes.dart';

final myLua = Mode(
    refs: {
      '~contains~1~contains~0': Mode(
          begin: "\\[=*\\[", end: "\\]=*\\]", contains: [Mode(self: true)]),
      '~contains~1': Mode(
          className: "comment",
          begin: "--\\[=*\\[",
          end: "\\]=*\\]",
          contains: [
            Mode(ref: '~contains~1~contains~0'),
            PHRASAL_WORDS_MODE,
            Mode(
                className: "doctag",
                begin: "(?:TODO|FIXME|NOTE|BUG|XXX):",
                relevance: 0)
          ],
          relevance: 10),
      '~contains~0': Mode(
          className: "comment",
          begin: "--(?!\\[=*\\[)",
          end: "\$",
          contains: [
            PHRASAL_WORDS_MODE,
            Mode(
                className: "doctag",
                begin: "(?:TODO|FIXME|NOTE|BUG|XXX):",
                relevance: 0)
          ]),
    },
    lexemes: "[a-zA-Z_]\\w*",
    keywords: {
      "literal": "true false nil",
      "keyword":
          "and break do else elseif end for goto if in local not or repeat return then until while",
      "built_in":
      // extra:
      //  _G _ENV _VERSION __index __newindex __mode __call __metatable __tostring __len __gc __add __sub __mul __div __mod __pow __concat __unm __eq __lt __le 
      // preload dofile
      
      "wait_trigger perform_action send_query assert collectgarbage error getfenv getmetatable ipairs load loadfile loadstringmodule next pairs pcall print rawequal rawget rawset require select setfenvsetmetatable tonumber tostring type unpack xpcall arg selfcoroutine resume yield status wrap create running debug getupvalue debug sethook getmetatable gethook setmetatable setlocal traceback setfenv getinfo setupvalue getlocal getregistry getfenv io lines write close flush open output type read stderr stdin input stdout popen tmpfile math log max acos huge ldexp pi cos tanh pow deg tan cosh sinh random randomseed frexp ceil floor rad abs sqrt modf asin min mod fmod log10 atan2 exp sin atan os exit setlocale date getenv difftime remove time clock tmpname rename execute package loadlib loaded loaders cpath config path seeall string sub upper len gfind rep find match char dump gmatch reverse byte gsub lower table setn insert getn maxn concat sort remove"
    },
    contains: [
      Mode(ref: '~contains~0'),
      Mode(ref: '~contains~1'),
      Mode(
          className: "function",
          beginKeywords: "function",
          end: "\\)",
          contains: [
            Mode(
                className: "title",
                begin: "([_a-zA-Z]\\w*\\.)*([_a-zA-Z]\\w*:)?[_a-zA-Z]\\w*",
                relevance: 0),
            Mode(
                className: "params",
                begin: "\\(",
                endsWithParent: true,
                contains: [Mode(ref: '~contains~0'), Mode(ref: '~contains~1')]),
            Mode(ref: '~contains~0'),
            Mode(ref: '~contains~1')
          ]),
      C_NUMBER_MODE,
      APOS_STRING_MODE,
      QUOTE_STRING_MODE,
      Mode(
          className: "string",
          begin: "\\[=*\\[",
          end: "\\]=*\\]",
          contains: [Mode(ref: '~contains~1~contains~0')],
          relevance: 5)
    ]);


Map<String, TextStyle> getScriptTheme({bool transparent = false}) {
  var scriptTheme = {
    'root': TextStyle(color: Color(0xffd6deeb), backgroundColor: transparent ? Colors.transparent : Colors.black),
    'keyword': TextStyle(color: Color(0xffc792ea)),
    'built_in': TextStyle(color: Color(0xffaddb67)),
    'type': TextStyle(color: Color(0xff82aaff)),
    'literal': TextStyle(color: Color(0xffff5874)),
    'number': TextStyle(color: Color(0xffF78C6C)),
    'regexp': TextStyle(color: Color(0xff5ca7e4)),
    'string': TextStyle(color: Color(0xffecc48d)),
    'subst': TextStyle(color: Color(0xffd3423e)),
    'symbol': TextStyle(color: Color(0xff82aaff)),
    'class': TextStyle(color: Color(0xffffcb8b)),
    'function': TextStyle(color: Color(0xff82AAFF)),
    'title': TextStyle(color: Color(0xffDCDCAA)),
    'params': TextStyle(color: Color(0xff7fdbca)),
    'comment': TextStyle(color: Color(0xff637777)),
    'doctag': TextStyle(color: Color(0xff7fdbca)),
    'meta': TextStyle(color: Color(0xff82aaff)),
    'meta-keyword': TextStyle(color: Color(0xff82aaff)),
    'meta-string': TextStyle(color: Color(0xffecc48d)),
    'section': TextStyle(color: Color(0xff82b1ff)),
    'tag': TextStyle(color: Color(0xff7fdbca)),
    'name': TextStyle(color: Color(0xff7fdbca)),
    'builtin-name': TextStyle(color: Color(0xff7fdbca)),
    'attr': TextStyle(color: Color(0xff7fdbca)),
    'attribute': TextStyle(color: Color(0xff80cbc4)),
    'variable': TextStyle(color: Color(0xffaddb67)),
    'bullet': TextStyle(color: Color(0xffd9f5dd)),
    'code': TextStyle(color: Color(0xff80CBC4)),
    'emphasis': TextStyle(color: Color(0xffc792ea)),
    'strong': TextStyle(color: Color(0xffaddb67), fontWeight: FontWeight.bold),
    'formula': TextStyle(color: Color(0xffc792ea)),
    'link': TextStyle(color: Color(0xffff869a)),
    'quote': TextStyle(color: Color(0xff697098)),
    'selector-tag': TextStyle(color: Color(0xffff6363)),
    'selector-id': TextStyle(color: Color(0xfffad430)),
    'selector-class':
        TextStyle(color: Color(0xffaddb67)),
    'selector-attr':
        TextStyle(color: Color(0xffc792ea)),
    'selector-pseudo':
        TextStyle(color: Color(0xffc792ea)),
    'template-tag': TextStyle(color: Color(0xffc792ea)),
    'template-variable': TextStyle(color: Color(0xffaddb67)),
    'addition':
        TextStyle(color: Color(0xffaddb67ff)),
    'deletion':
        TextStyle(color: Color(0xffEF535090)),
  };

  return scriptTheme;
}