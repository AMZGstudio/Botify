import 'package:client/home_pages/pages/guide_page.dart';
import 'package:client/home_pages/pages/scripts_page.dart';
import 'package:client/home_pages/pages/services_page.dart';
import 'package:client/objects/script.dart';
import 'package:client/objects/shared_data.dart';
import 'package:client/server_communication/serialization.dart';
import 'package:client/settings_page/settings.dart';
import 'package:client/theme.dart';
import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';
import 'package:provider/provider.dart';
import 'package:sidebarx/sidebarx.dart';
import 'package:shared_preferences/shared_preferences.dart';

class MyHomePage extends StatefulWidget {
  const MyHomePage({super.key});

  @override
  State<MyHomePage> createState() => _MyHomePageState();
}

class _MyHomePageState extends State<MyHomePage> {
  SharedData _data = SharedData();
  List<Script> scripts = [];

  void onTabTapped(Pages page) => setState(() {
        _data.currentPage = page;
      });

  int getIndexFromPage(Pages page) {
    switch (page) {
      case Pages.scriptsPage:
        return 0;
      case Pages.servicesPage:
        return 1;
      case Pages.guidePage:
        return 2;
      case Pages.settingsPage:
        return 3;

      default:
        return -1;
    }
  }

  void queryConnectedStatus() async {
    while (true) {
      _data.isConnectedToServer = false;

      if (_data.socket.isOpen) {
        _data.isConnectedToServer = true;
      }

      setState(() {});

      await Future.delayed(const Duration(seconds: 3));
    }
  }

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      queryConnectedStatus();
    });
  }

  @override
  Widget build(BuildContext context) {
    _data = Provider.of<SharedData>(context);

    bool showFadeIn = false;

    if (_data.fetch) {
      showFadeIn = true;

      _data.fetch = false;
      _data.loadScripts();
      _data.loadServices();
    } 
    Widget getCurrentBody() {
      if (_data.currentPage == Pages.scriptsPage)
        return ScriptsPage(showFadeIn: showFadeIn);
      if (_data.currentPage == Pages.servicesPage) return const ServicesPage();
      if (_data.currentPage == Pages.settingsPage) return const SettingsPage();
      if (_data.currentPage == Pages.guidePage) return const GuidePage();

      return const Placeholder();
    }

    Color selectedColor, unselectedColor, backgroundColor;

    if (Theme.of(context).brightness == Brightness.light) {
      selectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.2);
      unselectedColor =
          Theme.of(context).colorScheme.onSurface.withOpacity(0.1);
      backgroundColor =
          Theme.of(context).colorScheme.surfaceTint.withOpacity(0.1);
    } else {
      selectedColor = Theme.of(context).colorScheme.onSurface.withOpacity(0.2);
      unselectedColor =
          Theme.of(context).colorScheme.onSurface.withOpacity(0.1);
      backgroundColor =
          Theme.of(context).colorScheme.surfaceTint.withOpacity(0.05);
    }

    return Scaffold(
      body: Row(children: [
        SidebarX(
          headerBuilder: (context, val) {
            return Container(
              alignment: Alignment.bottomLeft,
              padding:
                  const EdgeInsets.only(left: 10, right: 10, top: 5, bottom: 5),
              child: Row(
                  //mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Tooltip(
                      message: _data.isConnectedToServer
                          ? "Status: Connected"
                          : "Status: Disconnected",
                      child: CircleAvatar(
                        backgroundColor: _data.isConnectedToServer
                            ? Colors.green
                            : Colors.red,
                        radius: 3,
                      ),
                    ),
                    const SizedBox(width: 10),
                    Text("Botify",
                        style: Theme.of(context)
                            .textTheme
                            .headlineSmall
                            ?.copyWith(
                                fontWeight: FontWeight.w900,
                                fontFamily: GoogleFonts.kanit().fontFamily)),
                    //SizedBox(width: 10,),
                    //Text("Connected", style: Theme.of(context).textTheme.bodySmall,)
                  ]),
            );
          },
          footerBuilder: (context, extended) {
            return Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                TextButton.icon(
                  onPressed: () {
                    onTabTapped(Pages.settingsPage);
                  },
                  icon: Icon(Icons.settings_outlined,
                      color: Theme.of(context).textTheme.bodyMedium!.color,
                      size: getIconSize()),
                  label: Text(
                    'Settings',
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                  style: TextButton.styleFrom(
                    padding: const EdgeInsets.symmetric(
                        horizontal: 10, vertical: 15),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                    ),
                  ),
                ),
                IconButton(
                  onPressed: () {
                    // remove all saved preferences
                    SharedPreferences.getInstance().then((prefs) {
                      prefs.clear();
                    });
                    _data.selfDestruct();
                  },
                  icon: const Icon(Icons.logout),
                  tooltip: "Logout",
                )
              ],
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
                onTap: () => onTabTapped(Pages.scriptsPage)),
            SidebarXItem(
                icon: Icons.rss_feed,
                label: 'Services',
                onTap: () => onTabTapped(Pages.servicesPage)),
            SidebarXItem(
                icon: Icons.help_center_outlined,
                label: 'Guide',
                onTap: () => onTabTapped(Pages.guidePage)),
          ],
        ),
        Expanded(child: getCurrentBody()),
      ]),
    );
  }
}
