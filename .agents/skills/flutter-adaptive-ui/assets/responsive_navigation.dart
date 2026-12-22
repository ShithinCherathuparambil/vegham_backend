import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';

/// Cubit managing destination selection for adaptive navigation.
class NavigationIndexCubit extends Cubit<int> {
  NavigationIndexCubit() : super(0);

  void select(int index) => emit(index);
}

/// Example of responsive navigation using Cubit that switches between
/// NavigationBar (bottom) and NavigationRail (side) based on window width.
class ResponsiveNavigationExample extends StatelessWidget {
  const ResponsiveNavigationExample({super.key});

  static const _destinations = [
    _AdaptiveDestination(Icons.home, 'Home'),
    _AdaptiveDestination(Icons.search, 'Search'),
    _AdaptiveDestination(Icons.person, 'Profile'),
  ];

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => NavigationIndexCubit(),
      child: const _ResponsiveNavigationContent(destinations: _destinations),
    );
  }
}

class _ResponsiveNavigationContent extends StatelessWidget {
  const _ResponsiveNavigationContent({required this.destinations});

  final List<_AdaptiveDestination> destinations;

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;

    return BlocBuilder<NavigationIndexCubit, int>(
      builder: (context, selectedIndex) {
        return width >= 600
            ? _buildLargeLayout(context, selectedIndex)
            : _buildSmallLayout(context, selectedIndex);
      },
    );
  }

  /// Layout for small screens - bottom navigation
  Widget _buildSmallLayout(BuildContext context, int selectedIndex) {
    return Scaffold(
      appBar: AppBar(title: Text(destinations[selectedIndex].label)),
      body: _DestinationBody(label: destinations[selectedIndex].label),
      bottomNavigationBar: NavigationBar(
        selectedIndex: selectedIndex,
        onDestinationSelected: (index) =>
            context.read<NavigationIndexCubit>().select(index),
        destinations: [
          for (final destination in destinations)
            NavigationDestination(
              icon: Icon(destination.icon),
              label: destination.label,
            ),
        ],
      ),
    );
  }

  /// Layout for large screens - side navigation rail
  Widget _buildLargeLayout(BuildContext context, int selectedIndex) {
    return Scaffold(
      body: Row(
        children: [
          NavigationRail(
            selectedIndex: selectedIndex,
            onDestinationSelected: (index) =>
                context.read<NavigationIndexCubit>().select(index),
            labelType: NavigationRailLabelType.all,
            destinations: [
              for (final destination in destinations)
                NavigationRailDestination(
                  icon: Icon(destination.icon),
                  label: Text(destination.label),
                ),
            ],
          ),
          Expanded(
            child: _DestinationBody(label: destinations[selectedIndex].label),
          ),
        ],
      ),
    );
  }
}

class _AdaptiveDestination {
  const _AdaptiveDestination(this.icon, this.label);

  final IconData icon;
  final String label;
}

class _DestinationBody extends StatelessWidget {
  const _DestinationBody({required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    return Center(child: Text(label));
  }
}
