import 'package:flutter/material.dart';

class MyHomePage extends StatefulWidget {
  const MyHomePage({super.key});

  @override
  State<MyHomePage> createState() => _MyHomePageState();
}

class _MyHomePageState extends State<MyHomePage> {

  void AddScript() {

  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        title: Text("Botify Client"),
      ),
      body: Text("Scripts: "),
      floatingActionButton: FloatingActionButton.extended(
        label: Text("Add Script"),
        onPressed: AddScript,
        tooltip: 'Increment',
        icon: const Icon(Icons.add),
      ),
    );
  }
}
