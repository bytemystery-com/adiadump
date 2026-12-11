# AdiaDump

AdiaDump is a personal project written in [Go](https://go.dev/) for downloading stored blood glucose readings from an Adia blood glucose meter and saving them to a CSV file.

![alt text](/doc/device.jpg "Device")

You will need the official data from the manufacture or you build your own one.  
You need:

To build your own cable, you will need:

- TSR 2.5 mm jack plug (3 contacts / 3 rings)
- USB-to-serial converter (3.3 V)
- Connecting wires and basic soldering equipment

The assignment of the rings are the following:

![alt text](/doc/plug_label.jpg "Plug with label")

**⚠️ IMPORTANT: Make sure that your USB-to-serial converter uses 3.3 V logic levels, NOT 5 V!  
Using 5 V may damage the blood glucose meter.**

## How to use

After downloading and extracting the zip file Start AdiaDump from a terminal with  
`go run .` in the project folder.  
First, select the serial port connected to your blood glucose meter:

![alt text](/doc/dev_select.jpg "Device select")

AdiaDump will then download all stored readings from the device:
![alt text](/doc/download.jpg "Data download")

Once the download is complete, the readings are saved to a CSV file.

## CSV format

The CSV file uses semicolons as delimiters and contains the following columns:  

- DateTime – Date and time of the reading
- Blood Glucose [mg/dl] – Blood glucose level in mg/dl
- Blood Glucose [mmol/l] – Blood glucose level in mmol/l
- Temperature [°C] – Device temperature

Example:  

```csv
DateTime;Blood Glucose [mg/dl];Blood Glucose [mmol/l];Temperature [°C]
18.11.2026 11:51;128;7,1;23,1
```

Author: Reiner Pröls  
License: MIT  

## Links

- [Readme](https://bytemystery-com.github.io/adiadump/)
- [Repository](https://github.com/bytemystery-com/adiadump/)

© Copyright Reiner Pröls, 2026-2027

