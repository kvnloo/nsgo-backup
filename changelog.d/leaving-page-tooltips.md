### Fixed

- Send every change of a tooltip to its view's name or description, not only the first until something else has all tooltips read again. (#6768 by @houko)
- Take a leaving page's tooltips off its views with their overlays; `nsgotest` stopped with "a commit missed changes it should have sent" as such a page left. (#6768 by @houko)
