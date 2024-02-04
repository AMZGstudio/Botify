import 'package:client/objects/script.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_highlight/flutter_highlight.dart';
import 'package:google_fonts/google_fonts.dart';

class ScriptPreview extends StatelessWidget {
  final Script script;
  final bool isOn = true;

  const ScriptPreview({super.key, required this.script});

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
                script.name,
                style: const TextStyle(
                  fontSize: 18,
                  fontWeight: FontWeight.bold,
                ),
              ),
              if (script.description.isNotEmpty) const SizedBox(height: 8),
              if (script.description.isNotEmpty)
                Text(
                  script.description,
                  style: const TextStyle(
                    fontSize: 14,
                  ),
                ),
              const SizedBox(height: 8),
              Expanded(child: HighlightView(
                script.code,
                language: 'lua',
                theme: getScriptTheme(context, transparent: true),
                textStyle: GoogleFonts.robotoMono().copyWith(overflow: TextOverflow.clip, ),
              ),),
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                //alignment: Alignment.bottomRight, 
                children: [
                  Icon(Icons.info_outline, color: Colors.white60, size: 18,),
                  Text("This script is active", style: Theme.of(context).textTheme.bodySmall!.copyWith(color: Colors.white60)),
                  Switch(onChanged: (value) {}, value: true, )]
              ),
            ],
          ),
        ),
      ),
    );
  }
}