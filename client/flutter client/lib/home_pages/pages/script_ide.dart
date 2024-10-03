

import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_code_editor/flutter_code_editor.dart';
import 'package:google_fonts/google_fonts.dart';


// ignore: implementation_imports
import 'package:highlight/src/mode.dart';
// ignore: implementation_imports
import 'package:highlight/src/common_modes.dart';

class ScriptIDE extends StatefulWidget {
  final List<String>? extraCustomWords;
  final CodeController controller;
  final String initialCode;
  final Offset offset;
  const ScriptIDE({super.key, required this.controller, required this.offset, required this.initialCode, this.extraCustomWords});

  @override
  State<ScriptIDE> createState() => _ScriptIDEState();
}

class _ScriptIDEState extends State<ScriptIDE> {  
  
  @override
  void initState() {
    widget.controller.autocompleter.wordBlacklist = ['trigger_wait', 'action_perform', 'query_send', 'print', 'sleep'];
    widget.controller.setLanguage(myLua, analyzer: const DefaultLocalAnalyzer());

    List<String> customWords = [
      "print()",
      "trigger_wait(serviceName, triggerName)", 
      "action_perform(serviceName, actionName, params...)", 
      "query_send(serviceName, query, params...)",
      "sleep(milleseconds)"
    ];

    if (widget.extraCustomWords != null) {
      customWords.addAll(widget.extraCustomWords!);
    }

    widget.controller.autocompleter.setCustomWords(customWords);
    widget.controller.text = widget.initialCode;

    super.initState();
  }

  @override
  Widget build(BuildContext context) {
      return Expanded(
        child: Container(
            clipBehavior: Clip.antiAlias,
            decoration: BoxDecoration(borderRadius: BorderRadius.circular(10), color: Theme.of(context).cardColor),
            margin: const EdgeInsets.only(left: 16, right: 16, bottom: 16),
            child: SingleChildScrollView(
              child: CodeTheme(
                data: CodeThemeData(styles: getScriptTheme(context, Theme.of(context).brightness == Brightness.dark)),
                child: CodeField(
                  controller: widget.controller,
                  popupOffset: widget.offset,
                  gutterStyle: const GutterStyle(margin: 10, width: 70),
                  textStyle: GoogleFonts.robotoMono().copyWith(fontSize: 14),
                ),
              ),
            ),
          ),
        
    );
  }
}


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
      // preload dofile seeall collectgarbage
      
      "trigger_wait action_perform query_send sleep assert error getfenv getmetatable ipairs load loadfile loadstringmodule next pairs pcall print rawequal rawget rawset require select setfenvsetmetatable tonumber tostring type unpack xpcall arg selfcoroutine resume yield status wrap create running debug getupvalue debug sethook getmetatable gethook setmetatable setlocal traceback setfenv getinfo setupvalue getlocal getregistry getfenv io lines write close flush open output type read stderr stdin input stdout popen tmpfile math log max acos huge ldexp pi cos tanh pow deg tan cosh sinh random randomseed frexp ceil floor rad abs sqrt modf asin min mod fmod log10 atan2 exp sin atan os exit setlocale date getenv difftime remove time clock tmpname rename execute package loadlib loaded loaders cpath config path string sub upper len gfind rep find match char dump gmatch reverse byte gsub lower table setn insert getn maxn concat sort remove"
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
