import 'package:client/home_pages/scripts_page.dart';
import 'package:client/home_pages/services_page.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';
import 'package:sidebarx/sidebarx.dart';

class MyHomePage extends StatefulWidget {
  const MyHomePage({super.key});

  @override
  State<MyHomePage> createState() => _MyHomePageState();
}

class _MyHomePageState extends State<MyHomePage> {
  SharedData _data = SharedData();
  List<Script> scripts = [];

  void onTabTapped(int index) => setState(() {
        switch (index) {
          case 0:
            _data.currentPage = Pages.scriptsPage;
            break;
          case 1:
            _data.currentPage = Pages.servicesPage;
            break;
        }
      });

  int getIndexFromPage(Pages page)
  {
    switch (page)
    {
      case Pages.scriptsPage: return 0;
      case Pages.servicesPage: return 1;

      default: return -1;
    }
  }

  
  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    if (_data.fetch) {
      _data.fetch = false;
      _data.loadScripts();
      _data.loadServices();
    }
    Widget getCurrentBody() {
      
      if (_data.currentPage == Pages.scriptsPage) return const ScriptsPage();
      if (_data.currentPage == Pages.servicesPage) return const ServicesPage();
  
      return const Placeholder();
    }

    Color selectedColor, unselectedColor, backgroundColor;

    if (Theme.of(context).brightness == Brightness.light)
    {
      selectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.2);
      unselectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.1);
      backgroundColor = Theme.of(context).colorScheme.surfaceTint.withOpacity(0.1);
    }
    else
    {
      selectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.2);
      unselectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.1);
      backgroundColor = Theme.of(context).colorScheme.surfaceTint.withOpacity(0.05);
    }
    
    return Scaffold(
      body: Row(children: [
        SidebarX(
          headerBuilder: (context, val) {
            return Container(
              alignment: Alignment.bottomLeft,
              padding:
                  const EdgeInsets.only(left: 10, right: 10, top: 5, bottom: 5),
              child: Text("Botify",
                  style: Theme.of(context).textTheme.headlineSmall?.copyWith(
                      fontWeight: FontWeight.w900,
                      fontFamily: GoogleFonts.kanit().fontFamily)),
            );
          },
          footerBuilder: (context, extended) {
            return Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: () {
                  onTabTapped(3);
                },
                icon: Icon(
                  Icons.settings_outlined,
                  color: Theme.of(context).textTheme.bodyMedium!.color, size: getIconSize()
                ),
                label: Text(
                  'Settings',
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
                style: TextButton.styleFrom(
                  padding:
                      const EdgeInsets.symmetric(horizontal: 10, vertical: 15),
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(10),
                  ),
                ),
              ),
            );
          },
          footerDivider: Divider(
              color: Theme.of(context).colorScheme.outline.withOpacity(0.6)),
          headerDivider: Divider(
              color: Theme.of(context).colorScheme.outline.withOpacity(0.6)),
          animationDuration: const Duration(seconds: 0),
          showToggleButton: false,
          extendedTheme: SidebarXTheme(
            width: 225,
            padding: const EdgeInsets.all(8),
            decoration: BoxDecoration(
                border: Border(
                    right: BorderSide(
                        color: Theme.of(context)
                            .colorScheme
                            .outline
                            .withOpacity(0.6))),
                color: Theme.of(context).colorScheme.background),
            textStyle: Theme.of(context).textTheme.bodyMedium,
            selectedTextStyle: Theme.of(context)
                .textTheme
                .bodyMedium
                ?.copyWith(fontWeight: FontWeight.bold),
            hoverTextStyle: Theme.of(context)
                .textTheme
                .bodyMedium
                ?.copyWith(fontWeight: FontWeight.bold),
            hoverColor: unselectedColor,
            itemTextPadding: const EdgeInsets.only(left: 8),
            selectedItemTextPadding: const EdgeInsets.only(left: 8),
            iconTheme: IconThemeData(
              size: getIconSize(),
            ),
            selectedIconTheme: IconThemeData(
              size: getIconSize(),
            ),
            itemDecoration: BoxDecoration(
              borderRadius: BorderRadius.circular(9),
              border: Border.all(color: Colors.transparent, width: 1),
              color: unselectedColor,
            ),
            selectedItemDecoration: BoxDecoration(
              borderRadius: BorderRadius.circular(9),
              border: Border.all(
                  color: Theme.of(context).colorScheme.primary, width: 1),
              color: selectedColor,
            ),
          ),
          controller: SidebarXController(
              selectedIndex: getIndexFromPage(_data.currentPage),
              extended: true),
          items: [
            SidebarXItem(
                icon: Icons.description_outlined,
                label: 'Scripts',
                onTap: () => onTabTapped(0)),
            SidebarXItem(
                icon: Icons.rss_feed,
                label: 'Services',
                onTap: () => onTabTapped(1)),
            
          ],
        ),
        Expanded(child: getCurrentBody()),
      ]),
    );
  }
}
