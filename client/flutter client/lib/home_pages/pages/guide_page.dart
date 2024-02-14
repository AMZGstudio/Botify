import 'package:client/objects/service.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';

class GuidePage extends StatefulWidget {
  const GuidePage({super.key});

  @override
  State<GuidePage> createState() => _GuidePageState();
}

class _GuidePageState extends State<GuidePage> {
  
  SharedData _data = SharedData();

  void addService() {}
  
  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    return Scaffold(
      appBar: AppBar(
        scrolledUnderElevation: 0,
        title: const Text("Guide"),
      ),

      body: SingleChildScrollView(
        child: Padding(
          padding: EdgeInsets.only(left: 14, right: 14, bottom: 14),
          child: Column(
            children: [
              // Wide rectangle on top
              Container(
                decoration: BoxDecoration(borderRadius: BorderRadius.circular(10), color: Theme.of(context).cardColor),
                margin: const EdgeInsets.all(4),
                width: double.infinity,
                //height: 200, // Adjust the height as needed
                child: Padding(
                  padding: EdgeInsets.all(10),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisAlignment: MainAxisAlignment.start,
                    children: [
                      Text("Overview", style: Theme.of(context).textTheme.bodyLarge!.copyWith(fontWeight: FontWeight.bold)),
                      SizedBox(height: 8,),
                      SelectableText("""There are 3 major functions you can use. trigger_wait(), action_perform(), and query_send(). The first one is used to wait for some event to happen on the server. The second one is used to perform some action on a device. Such as starting a program. The third one is used to query a device. In order to check some condition about the device. Such as the battery percentage. \n\nSee examples below:""",
                        style: TextStyle(fontFamily: GoogleFonts.robotoMono().fontFamily, fontSize: 14),
                          ),
                    ],
                  ),
                ),
              ),
              SizedBox(height: 8,),
              // Three tall and skinny containers below, evenly expanded
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                children: [
                  Expanded(
                    child: Container(
                      decoration: BoxDecoration(borderRadius: BorderRadius.circular(10), color: Theme.of(context).cardColor),
                      margin: const EdgeInsets.all(4),
                      //height: 400, // Adjust the height as needed
                      child: Padding(
                        padding: EdgeInsets.all(10),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.start,
                          children: [
                            Text("Triggers", style: Theme.of(context).textTheme.bodyLarge!.copyWith(fontWeight: FontWeight.bold)),
                            
                            SizedBox(height: 8,),
                            Container(
                              decoration: BoxDecoration(
                                color: Colors.black,
                                borderRadius: BorderRadius.circular(8.0),
                              ),
                              padding: EdgeInsets.all(6.0),
                              child: RichText(
                                text: TextSpan(
                                  children: [
                                    TextSpan(text: "trigger_wait", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                    TextSpan(text: "(serviceCode, triggerName)", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  ],
                                ),
                              ),
                            ),
                            SizedBox(height: 16,),
                            Text("Parameters:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- serviceCode (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the code for the service you want to wait for the trigger from.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 14,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- triggerName (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the name of the trigger.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                            SizedBox(height: 20,),

                            Text("Return Value:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- success (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "bool", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "Whether or not waiting for this trigger worked. If the service isn't conencted it would fail.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- values (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "list", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "The amount of values here will depend on which trigger it is. Each one will be in their respective type.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                          ],
                        ),

                      ),
                    ),
                  ),
                  SizedBox(width: 8,),
                  Expanded(
                    child: Container(
                      decoration: BoxDecoration(borderRadius: BorderRadius.circular(10), color: Theme.of(context).cardColor),
                      margin: const EdgeInsets.all(4),
                      //height: 400, // Adjust the height as needed
                      child: Padding(
                        padding: EdgeInsets.all(10),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.start,
                          children: [
                            Text("Actions", style: Theme.of(context).textTheme.bodyLarge!.copyWith(fontWeight: FontWeight.bold)),
                            
                            SizedBox(height: 12,),
                            Container(
                              decoration: BoxDecoration(
                                color: Colors.black,
                                borderRadius: BorderRadius.circular(8.0),
                              ),
                              padding: EdgeInsets.all(6.0),
                              child: RichText(
                                text: TextSpan(
                                  children: [
                                    TextSpan(text: "action_send", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                    TextSpan(text: "(serviceCode, actionName, params...)", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  ],
                                ),
                              ),
                            ),
                            SizedBox(height: 12,),
                            Text("Parameters:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- serviceCode (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the code for the service you want to wait for the trigger from.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- triggerName (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the name of the trigger.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                            SizedBox(height: 20,),

                            Text("Return Value:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- success (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "bool", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "Whether or not waiting for this trigger worked. If the service isn't conencted it would fail.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 12,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- values (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "list", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "The amount of values here will depend on which trigger it is. Each one will be in their respective type.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                          ],
                        ),

                      ),
                    ),
                  ),
                  SizedBox(width: 12,),
                  Expanded(
                    child: Container(
                      decoration: BoxDecoration(borderRadius: BorderRadius.circular(10), color: Theme.of(context).cardColor),
                      margin: const EdgeInsets.all(4),
                      //height: 400, // Adjust the height as needed
                      child: Padding(
                        padding: EdgeInsets.all(10),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.start,
                          children: [
                            Text("Queries", style: Theme.of(context).textTheme.bodyLarge!.copyWith(fontWeight: FontWeight.bold)),
                            
                            SizedBox(height: 8,),
                            Container(
                              decoration: BoxDecoration(
                                color: Colors.black,
                                borderRadius: BorderRadius.circular(8.0),
                              ),
                              padding: EdgeInsets.all(6.0),
                              child: RichText(
                                text: TextSpan(
                                  children: [
                                    TextSpan(text: "trigger_wait", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                    TextSpan(text: "(serviceCode, triggerName)", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  ],
                                ),
                              ),
                            ),
                            SizedBox(height: 8,),
                            Text("Parameters:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 8,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- serviceCode (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the code for the service you want to wait for the trigger from.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 8,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- triggerName (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "string", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "This is the name of the trigger.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                            SizedBox(height: 16,),

                            Text("Return Value:", style: Theme.of(context).textTheme.bodyMedium!.copyWith(fontWeight: FontWeight.bold)),
                            SizedBox(height: 8,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- success (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "bool", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "Whether or not waiting for this trigger worked. If the service isn't conencted it would fail.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                           
                            SizedBox(height: 8,),
                            RichText(
                              text: TextSpan(
                                children: [
                                  TextSpan(text: "- values (", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "list", style: TextStyle(color: Colors.green, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "): \n", style: TextStyle(color: Colors.white, fontFamily: GoogleFonts.robotoMono().fontFamily)),
                                  TextSpan(text: "The amount of values here will depend on which trigger it is. Each one will be in their respective type.", style: TextStyle(color: Colors.white54, fontSize: 16)),
                                ],
                              ),
                            ),
                          ],
                        ),

                      ),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
