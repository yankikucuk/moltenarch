// MoltenArch login screen for SDDM.
//
// A dark, calm greeter in the MoltenArch identity: the wallpaper behind a
// centred card with the wordmark, user and password fields and one accent
// coloured button. Session, keyboard layout and power controls sit in a
// quiet bar at the bottom. Colours and the wallpaper come from theme.conf.

import QtQuick 2.15
import SddmComponents 2.0

Rectangle {
    id: root
    width: 1920
    height: 1080
    color: "#0e0e10"

    // Palette (decision 13): shared dark base, one pastel accent.
    readonly property color accent: config.accent ? config.accent : "#f5b8c8"
    readonly property color accentAlt: config.accentAlt ? config.accentAlt : "#f9d5de"
    readonly property color surface: "#151517"
    readonly property color raised: "#1c1c20"
    readonly property color border: "#2a2a30"
    readonly property color foreground: "#f4f4f5"
    readonly property color foregroundDim: "#b4b4bc"
    readonly property color foregroundMuted: "#6f6f78"
    readonly property color urgent: "#f4a3a8"
    readonly property string fontFamily: config.fontFamily ? config.fontFamily : "monospace"

    property string message: ""
    property bool messageIsError: false

    TextConstants { id: textConstants }

    Connections {
        target: sddm
        function onLoginSucceeded() {
            root.message = textConstants.loginSucceeded
            root.messageIsError = false
        }
        function onLoginFailed() {
            root.message = textConstants.loginFailed
            root.messageIsError = true
            passwordField.text = ""
            passwordField.forceActiveFocus()
            shake.restart()
        }
    }

    function attemptLogin() {
        root.message = ""
        sddm.login(userField.text, passwordField.text, sessionSelector.index)
    }

    // Wallpaper, darkened so the card and the clock stay readable.
    Image {
        anchors.fill: parent
        source: config.background ? config.background : ""
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
    }
    Rectangle {
        anchors.fill: parent
        color: "#000000"
        opacity: 0.35
    }

    // Clock, top left.
    Column {
        anchors.left: parent.left
        anchors.top: parent.top
        anchors.margins: 48
        spacing: 4
        Text {
            id: clockTime
            color: root.foreground
            font.family: root.fontFamily
            font.pixelSize: 64
            font.weight: Font.Light
        }
        Text {
            id: clockDate
            color: root.foregroundDim
            font.family: root.fontFamily
            font.pixelSize: 18
        }
        Timer {
            interval: 1000
            running: true
            repeat: true
            triggeredOnStart: true
            onTriggered: {
                var now = new Date()
                clockTime.text = Qt.formatTime(now, "HH:mm")
                clockDate.text = Qt.formatDate(now, "dddd, d MMMM")
            }
        }
    }

    // Login card.
    Rectangle {
        id: card
        width: 440
        height: cardContent.height + 72
        anchors.centerIn: parent
        radius: 14
        color: root.surface
        border.width: 2
        border.color: root.accent

        SequentialAnimation {
            id: shake
            NumberAnimation { target: card; property: "anchors.horizontalCenterOffset"; to: -12; duration: 50 }
            NumberAnimation { target: card; property: "anchors.horizontalCenterOffset"; to: 12; duration: 50 }
            NumberAnimation { target: card; property: "anchors.horizontalCenterOffset"; to: -6; duration: 50 }
            NumberAnimation { target: card; property: "anchors.horizontalCenterOffset"; to: 0; duration: 50 }
        }

        Column {
            id: cardContent
            width: parent.width - 72
            anchors.centerIn: parent
            spacing: 14

            Text {
                text: "MoltenArch"
                color: root.foreground
                font.family: root.fontFamily
                font.pixelSize: 30
                font.weight: Font.Bold
            }
            Text {
                text: config.tagline ? config.tagline : "Make some wonders."
                color: root.accent
                font.family: root.fontFamily
                font.pixelSize: 14
            }
            Item { width: 1; height: 10 }

            // Username
            Rectangle {
                width: parent.width
                height: 46
                radius: 8
                color: root.raised
                border.width: 1
                border.color: userField.activeFocus ? root.accent : root.border
                TextInput {
                    id: userField
                    anchors.fill: parent
                    anchors.margins: 14
                    verticalAlignment: TextInput.AlignVCenter
                    color: root.foreground
                    font.family: root.fontFamily
                    font.pixelSize: 15
                    selectByMouse: true
                    text: userModel.lastUser
                    KeyNavigation.tab: passwordField
                    Keys.onReturnPressed: passwordField.forceActiveFocus()
                    Keys.onEnterPressed: passwordField.forceActiveFocus()
                }
                Text {
                    anchors.left: parent.left
                    anchors.leftMargin: 14
                    anchors.verticalCenter: parent.verticalCenter
                    text: textConstants.userName
                    color: root.foregroundMuted
                    font.family: root.fontFamily
                    font.pixelSize: 15
                    visible: userField.text.length === 0
                }
            }

            // Password
            Rectangle {
                width: parent.width
                height: 46
                radius: 8
                color: root.raised
                border.width: 1
                border.color: passwordField.activeFocus ? root.accent : root.border
                TextInput {
                    id: passwordField
                    anchors.fill: parent
                    anchors.margins: 14
                    verticalAlignment: TextInput.AlignVCenter
                    color: root.foreground
                    font.family: root.fontFamily
                    font.pixelSize: 15
                    echoMode: TextInput.Password
                    passwordCharacter: "•"
                    selectByMouse: true
                    focus: true
                    KeyNavigation.tab: userField
                    Keys.onReturnPressed: root.attemptLogin()
                    Keys.onEnterPressed: root.attemptLogin()
                }
                Text {
                    anchors.left: parent.left
                    anchors.leftMargin: 14
                    anchors.verticalCenter: parent.verticalCenter
                    text: textConstants.password
                    color: root.foregroundMuted
                    font.family: root.fontFamily
                    font.pixelSize: 15
                    visible: passwordField.text.length === 0
                }
                Text {
                    anchors.right: parent.right
                    anchors.rightMargin: 14
                    anchors.verticalCenter: parent.verticalCenter
                    text: "Caps Lock"
                    color: root.urgent
                    font.family: root.fontFamily
                    font.pixelSize: 12
                    visible: keyboard.capsLock
                }
            }

            // Login button
            Rectangle {
                width: parent.width
                height: 46
                radius: 8
                color: loginArea.pressed ? root.accentAlt : root.accent
                Text {
                    anchors.centerIn: parent
                    text: textConstants.login
                    color: "#0e0e10"
                    font.family: root.fontFamily
                    font.pixelSize: 15
                    font.weight: Font.Bold
                }
                MouseArea {
                    id: loginArea
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.attemptLogin()
                }
            }

            Text {
                width: parent.width
                text: root.message
                color: root.messageIsError ? root.urgent : root.foregroundDim
                font.family: root.fontFamily
                font.pixelSize: 13
                wrapMode: Text.WordWrap
                visible: text.length > 0
            }
        }
    }

    // Bottom bar: session, keyboard layout, power.
    Rectangle {
        anchors.left: parent.left
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        height: 56
        color: "#000000"
        opacity: 0.35
    }
    Row {
        anchors.left: parent.left
        anchors.bottom: parent.bottom
        anchors.margins: 16
        spacing: 24
        height: 24

        Row {
            spacing: 10
            anchors.verticalCenter: parent.verticalCenter
            Text {
                text: textConstants.session
                color: root.foregroundMuted
                font.family: root.fontFamily
                font.pixelSize: 13
                anchors.verticalCenter: parent.verticalCenter
            }
            ComboBox {
                id: sessionSelector
                width: 220
                height: 30
                model: sessionModel
                index: sessionModel.lastIndex
                color: root.raised
                borderColor: root.border
                textColor: root.foreground
                menuColor: root.raised
                hoverColor: root.accent
                focusColor: root.accent
                font.family: root.fontFamily
                font.pixelSize: 13
                // The stock arrow box is white; blend it into the field.
                arrowColor: root.raised
                arrowIcon: ""
                KeyNavigation.backtab: passwordField
            }
        }
        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: keyboard.layouts.length > 0 ? keyboard.layouts[keyboard.currentLayout].shortName.toUpperCase() : ""
            color: root.foregroundDim
            font.family: root.fontFamily
            font.pixelSize: 13
        }
    }
    Row {
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        anchors.margins: 16
        spacing: 8
        height: 24

        Rectangle {
            width: rebootLabel.width + 24
            height: 30
            radius: 6
            color: rebootArea.containsMouse ? root.raised : "transparent"
            visible: sddm.canReboot
            Text {
                id: rebootLabel
                anchors.centerIn: parent
                text: textConstants.reboot
                color: root.foregroundDim
                font.family: root.fontFamily
                font.pixelSize: 13
            }
            MouseArea {
                id: rebootArea
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: sddm.reboot()
            }
        }
        Rectangle {
            width: powerLabel.width + 24
            height: 30
            radius: 6
            color: powerArea.containsMouse ? root.raised : "transparent"
            visible: sddm.canPowerOff
            Text {
                id: powerLabel
                anchors.centerIn: parent
                text: textConstants.shutdown
                color: root.foregroundDim
                font.family: root.fontFamily
                font.pixelSize: 13
            }
            MouseArea {
                id: powerArea
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: sddm.powerOff()
            }
        }
    }

    Component.onCompleted: {
        if (userField.text.length === 0) {
            userField.forceActiveFocus()
        } else {
            passwordField.forceActiveFocus()
        }
    }
}
