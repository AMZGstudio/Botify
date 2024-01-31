import 'package:client/objects/script.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

class ScriptPreview extends StatelessWidget {
  final Script script;

  const ScriptPreview({required this.script});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 20,
      width: 200, // Set a fixed width for the cards
      child: Card(
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(15.0),
        ),
        color: Theme.of(context).colorScheme.background,
        child: Padding(
          padding: const EdgeInsets.all(8.0),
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
              Text(
                script.code,
                style: GoogleFonts.robotoMono(
                  fontSize: 12,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}