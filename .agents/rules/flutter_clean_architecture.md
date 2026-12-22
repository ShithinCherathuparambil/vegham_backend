# Scalable Architecture, BLoC/Cubit, DI, & Clean Code Rules

## Mandatory Architectural Guidelines
1. **Clean Architecture Structure**:
   - **Domain Layer (`domain/`)**: Pure Dart only. Contains `entities/`, `repositories/` (abstract interfaces), and `usecases/`. Must never import Flutter UI packages or Dio.
   - **Data Layer (`data/`)**: Contains `models/` (DTOs with mapping methods `toEntity()`), `datasources/` (remote and local), and `repositories/` (concrete repository implementations).
   - **Presentation Layer (`presentation/`)**: Contains `bloc/` or `cubit/`, `pages/`, and `widgets/`.

2. **STRICT State Management (NO `setState()`, ONLY flutter_bloc)**:
   - **`setState()` is strictly prohibited across the entire project**. Do not use `StatefulWidget` with `setState()` for tabs, toggles, form fields, cards, dialogs, or business logic.
   - Use **Cubit** for linear state flows (tabs, toggles, forms, simple fetch/submit, filter selections).
   - Use **BLoC** for complex, asynchronous event flows (event transformations, live streams, debouncing).
   - Use **`BlocSelector`** for fine-grained sub-property rebuilds.
   - All state classes must be immutable. Define explicit states: `Initial`, `Loading`, `Success<T>`, `Failure(String message)`.
   - Minimize widget rebuilds using `buildWhen` and `listenWhen`.

3. **Dependency Injection (Injectable + GetIt)**:
   - Always use constructor injection.
   - Annotate Datasources with `@lazySingleton`.
   - Annotate Repository Implementations with `@LazySingleton(as: AbstractRepository)`.
   - Annotate UseCases, Cubits, and BLoCs with `@injectable`.
   - Re-run `dart run build_runner build --delete-conflicting-outputs` whenever DI annotations change.

4. **Network Integration (DioClient)**:
   - Centralize network requests in remote datasources using `DioClient`.
   - Catch `ApiException` and `NoInternetException` in repositories; map errors into clean domain entities/failures.

5. **Clean Code & UI Quality**:
   - Spacing and sizing: Use `flutter_screenutil` (`.w`, `.h`, `.sp`, `.r`) and `Gap`.
   - Colors: Always reference `AppColors`.
   - Typography: Always reference `AppTextStyle`.
   - Localization: All UI strings must use `context.l10n.<key>`.
   - Constructors: Use `const` wherever possible.
