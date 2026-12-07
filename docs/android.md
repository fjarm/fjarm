# Summary

Multi-module Android app built following MVI and Clean Architecture.

## Project structure

The project contains the following top-level Gradle modules:

* `:android:app` - contains Android Application Gradle modules such as `:android:app:fjarm`
* `:android:feature` - contains Android Library Gradle modules that host UI features such as `:android:feature:loginAndSignUp`
    * `:android:feature:{Feature Name}:api` - contains navigation keys (i.e. `NavKey` implementations) for each feature such as `:android:feature:loginAndSignUp:api`
    * `:android:feature:{Feature Name}:impl` - contains the UI code (i.e. `@Composable` functions and `ViewModel` classes) for each feature such as `:android:feature:loginAndSignUp:impl`
    * `:android:feature:{Feature Name}:library` - contains pure Kotlin Gradle modules that host feature-supporting code such as use-cases and repositories in `:android:feature:login:library`
* `:android:library` - contains Android Library and pure Kotlin Gradle modules that host globally shared code such as `:android:library:navigation` or `:android:library:serverTransport`

`:build-logic` is a special top-level Gradle module that contains convention plugins.

## JDK Version Pinning

Both local builds and CI workflows are intentionally pinned to **JDK 21 LTS**:

* **Build configuration**: [SdkConfig.kt](../build-logic/convention/src/main/kotlin/SdkConfig.kt) defines `jDKVersion = 21` and `javaVersion = JavaVersion.VERSION_21`, and [KotlinConfig.kt](../build-logic/convention/src/main/kotlin/KotlinConfig.kt) configures `jvmToolchain(21)` without a toolchain auto-download resolver in [settings.gradle.kts](../settings.gradle.kts).
* **Daemon JDK vs. Android bytecode target**: While newer Gradle/Kotlin/AGP releases can run the Gradle daemon on a newer JDK (such as JDK 25), Android's D8/R8 dexer and ART runtime target up to Java 21 bytecode. Keeping the daemon and toolchain aligned on JDK 21 avoids toolchain resolution failures and daemon-vs-toolchain drift.
* **Local and CI parity**: Stable Android Studio releases bundle a JDK 21 JetBrains Runtime (JBR), and GitHub Actions workflows (`actions/setup-java`) are pinned to JDK 21 to maintain parity across Gradle, Robolectric, and CodeQL. Automated `java-jdk` bumps are disabled in Renovate — see [renovate.md](./renovate.md#jdk-21-lts-pinning) for the policy and when to revisit.

## AGP and Gradle version compatibility

The required AGP version for each Gradle version can be found [at this link](https://developer.android.com/build/releases/about-agp#updating-gradle).

Upgrade Gradle in the CLI like so:

```bash
./gradlew wrapper --gradle-version 9.3.1
```

The command may need to be run twice.

## Android Studio and AGP version compatibility

The required Android Studio version for each AGP version can be found [at this link](https://developer.android.com/build/releases/about-agp#android_gradle_plugin_and_android_studio_compatibility).

## Convention plugins

The app uses the following Gradle convention plugins all defined in [build-logic](../build-logic/convention/src/main/kotlin):

* `convention.android.application`
* `convention.android.library`
* `convention.compose`
* `convention.compose.metrics`
* `convention.hilt`
* `convention.roborazzi`

Each plugin implementation is described in the `implementationClass` field in the [build.gradle.kts](../build-logic/convention/build.gradle.kts)
file.

Common dependencies added by each plugin are defined in the [Dependencies.kt](../build-logic/convention/src/main/kotlin/Dependencies.kt) file.
