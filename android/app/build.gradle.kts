plugins {
    id("com.android.application")
}

// The release version comes from the tag: -PversionName=0.2.0. versionCode
// must grow with every release, so it's built from the version:
// 0.2.0 -> 200, 1.4.12 -> 10412.
val appVersion = (findProperty("versionName") as String?) ?: "0.0.0-dev"
val appVersionCode = appVersion.substringBefore('-').split('.').map { it.toIntOrNull() ?: 0 }
    .let { (it.getOrElse(0) { 0 } * 10000 + it.getOrElse(1) { 0 } * 100 + it.getOrElse(2) { 0 }).coerceAtLeast(1) }

// Release signing. CI passes the key through the environment; without it a
// release build stays unsigned (debug builds use the usual debug key).
val keystore = System.getenv("SLOOP_KEYSTORE")?.takeIf { it.isNotBlank() }?.let(::file)

android {
    namespace = "io.github.davidyusaku13.sloop.camera"
    compileSdk = 36

    defaultConfig {
        applicationId = "io.github.davidyusaku13.sloop.camera"
        minSdk = 26
        targetSdk = 36
        versionCode = appVersionCode
        versionName = appVersion
    }

    signingConfigs {
        if (keystore != null) {
            create("release") {
                storeFile = keystore
                storeType = "PKCS12"
                storePassword = System.getenv("SLOOP_KEYSTORE_PASSWORD")
                keyAlias = System.getenv("SLOOP_KEY_ALIAS") ?: "sloop"
                keyPassword = System.getenv("SLOOP_KEYSTORE_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"))
            if (keystore != null) signingConfig = signingConfigs.getByName("release")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    testImplementation("junit:junit:4.13.2")
}
