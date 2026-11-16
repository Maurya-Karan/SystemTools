import java.io.BufferedReader;
import java.io.File;
import java.io.FileReader;
import java.io.IOException;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Scanner;

public class jsonparser {

    public static ArrayList<String> tokens = new ArrayList<>();

    public static void lexer(String filepath) {
        try {
            BufferedReader reader = new BufferedReader(new FileReader(filepath));
            String line;
            while ((line = reader.readLine()) != null) {
                String temp = "";
                line = line.trim();
                for (char c : line.toCharArray()) {
                    if (c == '{' || c == '}' || c == ':' || c == ',') {
                        if (temp != "") {
                            tokens.add(temp);
                            tokens.add(String.valueOf(c));
                            temp = "";
                        }
                    } else if (c == ' ') {
                    } else {
                        temp += c;
                    }
                }
            }
        } catch (IOException e) {
            e.printStackTrace();
        }
    }

    public static void parser(){
        
        ArrayDeque<String> brackets = new ArrayDeque<>();
        ArrayDeque<String> colon = new ArrayDeque<>();
        ArrayDeque<String> comma = new ArrayDeque<>();
        ArrayDeque<String> keyval = new ArrayDeque<>();


        for(String token: tokens){
            if(token == "{" || token == "}"){
                brackets.push(token);
            }
            else if( token == ":"){
                colon.push(token);
            }
            else if(token == ","){
                comma.push(token);
            }
            else{
                keyval.push(token);
            }
        }
        

    }

    public static void main(String[] args) {
        Scanner sc = new Scanner(System.in);
        String filepath;
        if (args.length < 1) {
            System.out.println("Enter the file name to parse.");
            filepath = sc.nextLine();
        } else {
            filepath = args[0];
        }
        parser(filepath);
        System.out.println(tokens);

    }
}