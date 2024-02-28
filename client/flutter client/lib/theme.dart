import 'package:client/utils/theme_provider.dart';
import 'package:flutter/material.dart';
import 'package:flutter_highlight/themes/dark.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:highlight/highlight.dart';

double getIconSize() {
  return 20;
}

// GENERATED CODE - DO NOT MODIFY BY HAND

//import 'package:flutter_code_editor/src/mode.dart';
//import '../src/common_modes.dart';

Map<String, TextStyle> getScriptTheme(context, bool dark, {bool transparent = false}) {

  var scriptThemeDark = {
    'root': TextStyle(
        color: const Color(0xffd6deeb),
        backgroundColor:
            transparent ? Colors.transparent : Theme.of(context).cardColor),
    'keyword': const TextStyle(color: Color(0xffc792ea)),
    'built_in': const TextStyle(color: Color(0xffaddb67)),
    'type': const TextStyle(color: Color(0xff82aaff)),
    'literal': const TextStyle(color: Color(0xffff5874)),
    'number': const TextStyle(color: Color(0xffF78C6C)),
    'regexp': const TextStyle(color: Color(0xff5ca7e4)),
    'string': const TextStyle(color: Color(0xffecc48d)),
    'subst': const TextStyle(color: Color(0xffd3423e)),
    'symbol': const TextStyle(color: Color(0xff82aaff)),
    'class': const TextStyle(color: Color(0xffffcb8b)),
    'function': const TextStyle(color: Color(0xff82AAFF)),
    'title': const TextStyle(color: Color(0xffDCDCAA)),
    'params': const TextStyle(color: Color(0xff7fdbca)),
    'comment': const TextStyle(color: Color(0xff637777)),
    'doctag': const TextStyle(color: Color(0xff7fdbca)),
    'meta': const TextStyle(color: Color(0xff82aaff)),
    'meta-keyword': const TextStyle(color: Color(0xff82aaff)),
    'meta-string': const TextStyle(color: Color(0xffecc48d)),
    'section': const TextStyle(color: Color(0xff82b1ff)),
    'tag': const TextStyle(color: Color(0xff7fdbca)),
    'name': const TextStyle(color: Color(0xff7fdbca)),
    'builtin-name': const TextStyle(color: Color(0xff7fdbca)),
    'attr': const TextStyle(color: Color(0xff7fdbca)),
    'attribute': const TextStyle(color: Color(0xff80cbc4)),
    'variable': const TextStyle(color: Color(0xffaddb67)),
    'bullet': const TextStyle(color: Color(0xffd9f5dd)),
    'code': const TextStyle(color: Color(0xff80CBC4)),
    'emphasis': const TextStyle(color: Color(0xffc792ea)),
    'strong':
        const TextStyle(color: Color(0xffaddb67), fontWeight: FontWeight.bold),
    'formula': const TextStyle(color: Color(0xffc792ea)),
    'link': const TextStyle(color: Color(0xffff869a)),
    'quote': const TextStyle(color: Color(0xff697098)),
    'selector-tag': const TextStyle(color: Color(0xffff6363)),
    'selector-id': const TextStyle(color: Color(0xfffad430)),
    'selector-class': const TextStyle(color: Color(0xffaddb67)),
    'selector-attr': const TextStyle(color: Color(0xffc792ea)),
    'selector-pseudo': const TextStyle(color: Color(0xffc792ea)),
    'template-tag': const TextStyle(color: Color(0xffc792ea)),
    'template-variable': const TextStyle(color: Color(0xffaddb67)),
    'addition':
        const TextStyle(color: Color(0xffaddb67ff)),
    'deletion':
        const TextStyle(color: Color(0xffef535090)),
  };

  var scriptThemeLight = {
    'root':
      TextStyle(color: Color(0xff434f54), backgroundColor: transparent ? Colors.transparent : Theme.of(context).cardColor),
  'subst': TextStyle(color: Color(0xff434f54)),
  'keyword': TextStyle(color: Color(0xff00979D)),
  'attribute': TextStyle(color: Color(0xff00979D)),
  'selector-tag': TextStyle(color: Color(0xff00979D)),
  'doctag': TextStyle(color: Color(0xff00979D)),
  'name': TextStyle(color: Color(0xff00979D)),
  'built_in': TextStyle(color: Color(0xffD35400)),
  'literal': TextStyle(color: Color(0xffD35400)),
  'bullet': TextStyle(color: Color(0xffD35400)),
  'code': TextStyle(color: Color(0xffD35400)),
  'addition': TextStyle(color: Color(0xffD35400)),
  'regexp': TextStyle(color: Color(0xff00979D)),
  'symbol': TextStyle(color: Color(0xff00979D)),
  'variable': TextStyle(color: Color(0xff00979D)),
  'template-variable': TextStyle(color: Color(0xff00979D)),
  'link': TextStyle(color: Color(0xff00979D)),
  'selector-attr': TextStyle(color: Color(0xff00979D)),
  'selector-pseudo': TextStyle(color: Color(0xff00979D)),
  'type': TextStyle(color: Color(0xff005C5F)),
  'string': TextStyle(color: Color(0xff005C5F)),
  'selector-id': TextStyle(color: Color(0xff005C5F)),
  'selector-class': TextStyle(color: Color(0xff005C5F)),
  'quote': TextStyle(color: Color(0xff005C5F)),
  'template-tag': TextStyle(color: Color(0xff005C5F)),
  'deletion': TextStyle(color: Color(0xff005C5F)),
  'title': TextStyle(color: Color(0xff880000), fontWeight: FontWeight.bold),
  'section': TextStyle(color: Color(0xff880000), fontWeight: FontWeight.bold),
  'comment': TextStyle(color: Color.fromRGBO(149, 165, 166, .8)),
  'meta-keyword': TextStyle(color: Color(0xff728E00)),
  'meta': TextStyle(color: Color(0xff434f54)),
  'emphasis': TextStyle(fontStyle: FontStyle.italic),
  'strong': TextStyle(fontWeight: FontWeight.bold),
  'function': TextStyle(color: Color(0xff728E00)),
  'number': TextStyle(color: Color(0xff8A7B52)),
  };

  return dark ? scriptThemeDark : scriptThemeLight;
}
