import 'package:client/objects/script.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_highlight/flutter_highlight.dart';
import 'package:flutter_switch/flutter_switch.dart';
import 'package:google_fonts/google_fonts.dart';

class ScriptPreview extends StatefulWidget {
  final Script script;

  const ScriptPreview({super.key, required this.script});

  @override
  State<ScriptPreview> createState() => _ScriptPreviewState();
}

class _ScriptPreviewState extends State<ScriptPreview> {
  bool isOn = true;
  String getSubtitle() {
    if (isOn) {
      return "This script is on";
    }
    else {
      return "This script is off";
    }
  }

  String getTooltip() {
    if (isOn) {
      return "This script is currently running";
    }
    else {
      return "This script is not running";
    }
  }

  Color bottomColor() {
    return Theme.of(context).brightness == Brightness.dark ? Colors.white60 : Colors.black87;
  }

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 200,
      child: Card(
        clipBehavior: Clip.antiAlias,
        margin: const EdgeInsets.all(0),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10.0),
        ),
        color: Theme.of(context).cardColor,
        child: Padding(
          padding: const EdgeInsets.all(10.0),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                widget.script.name,
                style: const TextStyle(
                  fontSize: 18,
                  fontWeight: FontWeight.bold,
                ),
              ),
              if (widget.script.description.isNotEmpty) const SizedBox(height: 8),
              if (widget.script.description.isNotEmpty)
                Text(
                  widget.script.description,
                  style: const TextStyle(
                    fontSize: 14,
                  ),
                ),
              const SizedBox(height: 8),
              Expanded(child: HighlightView(
                widget.script.code,
                language: 'lua',
                theme: getScriptTheme(context, Theme.of(context).brightness == Brightness.dark, transparent: true),
                textStyle: GoogleFonts.robotoMono().copyWith(overflow: TextOverflow.clip, ),
              ),),
              Row(
                //mainAxisAlignment: MainAxisAlignment.spaceBetween,
                //alignment: Alignment.bottomRight, 
                children: [
                  Tooltip(message: getTooltip(), child: Icon(Icons.info_outline, color: bottomColor(), size: 18)),
                  const SizedBox(width: 5,),
                  Text(getSubtitle(), style: Theme.of(context).textTheme.bodySmall!.copyWith(color: bottomColor())),
                  const Spacer(),
                  FlutterSwitch(
                    activeColor: Theme.of(context).colorScheme.primary,
                    activeTextFontWeight: FontWeight.bold,
                    inactiveTextFontWeight: FontWeight.bold,
                    activeTextColor: Colors.white,
                    inactiveColor: Colors.white10,
                    switchBorder: Border.all(color: Colors.white24, width: 2),
                    width: 60.0,
                    height: 28.0,
                    valueFontSize: 14.0,
                    toggleSize: 20.0,
                    value: isOn,
                    borderRadius: 20.0,
                    padding: 2.0,
                    showOnOff: true,
                    onToggle: (val) {
                      setState(() {
                        isOn = val;
                      });
                    },
                  ),
                  //Switch(onChanged: (value) {}, value: isOn, )
                  ]
              ),
            ],
          ),
        ),
      ),
    );
  }
}
